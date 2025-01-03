package langprocessor

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/datadog/preload_go/ignoretype"
	"go.uber.org/zap"
)

type Java struct {
	logger *zap.Logger
	ic     InjectConfig

	location *string
}

func NewJavaProcessor(logger *zap.Logger, ic InjectConfig, location *string) *Java {
	return &Java{
		logger:   logger,
		ic:       ic,
		location: location,
	}
}

func (j *Java) Version() string {
	return versionForLocation(j.InstallationLocation(), j.logger)
}

func (Java) Name() string {
	return "jvm"
}

func (j Java) Match(exeFile string) bool {
	return true
}

func (Java) Ignore(args []string, envs []string) ignoretype.IgnoreType {
	ignoreArgs := map[string]bool{
		"-version":     true,
		"-Xshare:dump": true,
		"/usr/share/ca-certificates-java/ca-certificates-java.jar": true,
	}

	// Check simple args on builtIn list.
	for _, v := range args {
		if ignoreArgs[v] {
			return ignoretype.IgnoreTypeBuiltinArg
		}
		// don't instrument if javaagent is already there on the command line
		if strings.HasPrefix(v, "-javaagent:") && strings.Contains(v, datadogJavaAgent) {
			return ignoretype.IgnoreTypeAlreadyInstrumented
		}
	}

	// also don't instrument if the javaagent is there in the environment variable JAVA_TOOL_OPTIONS and friends
	toolOptionEnvs := map[string]bool{
		// These are the environment variables that are used to pass options to the JVM
		"JAVA_TOOL_OPTIONS": true,
		"_JAVA_OPTIONS":     true,
		"JDK_JAVA_OPTIONS":  true,
		// I'm pretty sure these won't be necessary, as they should be parsed before the JVM sees them
		// but there's no harm in including them
		"JAVA_OPTIONS":  true,
		"CATALINA_OPTS": true,
		"JDPA_OPTS":     true,
	}
	for _, v := range envs {
		name, val, _ := strings.Cut(v, "=")
		if toolOptionEnvs[name] {
			if strings.Contains(val, "-javaagent:") && strings.Contains(val, datadogJavaAgent) {
				return ignoretype.IgnoreTypeAlreadyInstrumented
			}
		}
	}

	return ignoretype.IgnoreTypeNone
}

const datadogJavaAgent = "dd-java-agent.jar"

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (j *Java) InstallationLocation() string {
	if j.location == nil {
		j.location = ptr(j.ic.findInstallationLocation(
			j.logger,
			"datadog-apm-library-java", datadogJavaAgent,
			"java",
		))
	}

	return *j.location
}

func (j *Java) LanguageSupport(pi ProcessInfo) ([]EnvVar, error) {
	location := j.InstallationLocation()
	envVars, err := mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name: "JAVA_TOOL_OPTIONS",
			// having dd_crash_uploader.sh in path argument of -XX:OnError will trigger the automatic generation of the crash upload script
			// having dd_ome_notifier.sh in path argument of -XX:OnOutOfMemory error will trigger generation of OOME notifier script
			Val:    fmt.Sprintf("-javaagent:%s -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %%p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %%p\"", filepath.Join(location, datadogJavaAgent)),
			Sep:    " ",
			MaxLen: 1024,
		},
	})
	if err != nil {
		return nil, SkipLanguageSupportError{ReasonTag: "env_var_too_long", Reason: err.Error()}
	}

	return envVars, nil
}
