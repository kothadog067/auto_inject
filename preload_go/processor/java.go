//go:build linux

package processor

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/hashicorp/go-version"

	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/inject"
)

func NewJava(ic inject.Config) *Java {
	return &Java{Config: ic}
}

type Java struct {
	Config inject.Config

	location *string
}

func (j *Java) Version() string {
	return versionForLocation(j.InstallationLocation(), j.Config.Logger)
}

func (Java) Name() string {
	return "jvm"
}

func (Java) Ignore(args []string, envs []string) IgnoreType {
	ignoreArgs := map[string]bool{
		"-version":     true,
		"-Xshare:dump": true,
		"/usr/share/ca-certificates-java/ca-certificates-java.jar": true,
	}

	// Check simple args on builtIn list.
	for _, v := range args {
		if ignoreArgs[v] {
			return IgnoreTypeBuiltinArg
		}
		// don't instrument if javaagent is already there on the command line
		if strings.HasPrefix(v, "-javaagent:") && strings.Contains(v, datadogJavaAgent) {
			return IgnoreTypeAlreadyInstrumented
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
				return IgnoreTypeAlreadyInstrumented
			}
		}
	}

	return IgnoreTypeNone
}

const datadogJavaAgent = "dd-java-agent.jar"

// Default maximum supported Java version. Can be overridden via DD_JAVA_MAX_VERSION_SUPPORTED env
// var, or by setting DD_INJECT_FORCE to 1 or true.
// Update this value when new Java versions are officially supported.
const javaMaxVersionSupported = 25

func getJavaMaxVersionSupported(envs []string) int {
	for _, env := range envs {
		if strings.HasPrefix(env, "DD_JAVA_MAX_VERSION_SUPPORTED=") {
			_, val, _ := strings.Cut(env, "=")
			if maxVersion, err := strconv.Atoi(val); err == nil && maxVersion > 0 {
				return maxVersion
			}
		}
	}
	return javaMaxVersionSupported
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (j *Java) InstallationLocation() string {
	if j.location == nil {
		j.location = ptr(j.Config.FindInstallationLocation(
			"datadog-apm-library-java", datadogJavaAgent,
			"java",
		))
	}

	return *j.location
}

func (j *Java) LanguageSupport(pi inject.Process) ([]env.Var, error) {
	// Block instrumentation for unsupported Java versions unless DD_INJECT_FORCE is set to 1 or true
	if pi.CmdlineLanguage.Version != nil {
		maxVersion := getJavaMaxVersionSupported(pi.Envs)
		segments := pi.CmdlineLanguage.Version.Segments()
		majorVersion := 0
		if len(segments) > 0 {
			majorVersion = segments[0]
		}
		if majorVersion > maxVersion {
			forceEnabled := false
			for _, env := range pi.Envs {
				if env == "DD_INJECT_FORCE=1" || env == "DD_INJECT_FORCE=true" {
					forceEnabled = true
					break
				}
			}

			if !forceEnabled {
				return nil, SkipLanguageSupportError{
					ReasonTag: fmt.Sprintf("java_%s", pi.CmdlineLanguage.Version.String()),
					Reason:    fmt.Sprintf("Java version %s is greater than maximum supported version %d and is not supported. Set DD_INJECT_FORCE=1 to allow instrumentation of unsupported versions.", pi.CmdlineLanguage.Version.String(), maxVersion),
				}
			}
			j.Config.Logger.Info(
				fmt.Sprintf("Java version %s exceeds maximum supported version %d, but instrumentation allowed via DD_INJECT_FORCE", pi.CmdlineLanguage.Version.String(), maxVersion),
			)
		}
	}

	location := j.InstallationLocation()
	jAgentPath := filepath.Join(location, datadogJavaAgent)
	if _, err := os.Stat(jAgentPath); err != nil {
		return nil, SkipLanguageSupportError{ReasonTag: "java_agent_missing", Reason: err.Error()}
	}

	onErrorOption := " -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\""
	onOutOfMemoryErrorOption := " -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""

	for _, env := range pi.Envs {
		if strings.HasPrefix(env, "JAVA_TOOL_OPTIONS=") {
			if strings.Contains(env, "-XX:OnError=") {
				onErrorOption = ""
			}
			if strings.Contains(env, "-XX:OnOutOfMemoryError=") {
				onOutOfMemoryErrorOption = ""
			}
		}
	}

	// having dd_crash_uploader.sh in path argument of -XX:OnError will trigger the automatic generation of the crash upload script
	// having dd_ome_notifier.sh in path argument of -XX:OnOutOfMemory error will trigger generation of OOME notifier script
	javaToolOptionsVal := fmt.Sprintf("-javaagent:%s -XX:+IgnoreUnrecognizedVMOptions%s -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%%p.log%s", jAgentPath, onErrorOption, onOutOfMemoryErrorOption)

	// --enable-native-access flag is only added if Java version is >= 24.0.0
	if pi.CmdlineLanguage.Version != nil && pi.CmdlineLanguage.Version.GreaterThanOrEqual(version.Must(version.NewVersion("24.0.0"))) {
		javaToolOptionsVal = "--enable-native-access=ALL-UNNAMED " + javaToolOptionsVal
	}

	envVars, err := env.Merged(pi.Envs, []env.ValMerge{
		{
			Name:   "JAVA_TOOL_OPTIONS",
			Val:    javaToolOptionsVal,
			Sep:    " ",
			MaxLen: 1024,
		},
	})
	if err != nil {
		return nil, SkipLanguageSupportError{ReasonTag: "env_var_too_long", Reason: err.Error()}
	}

	return envVars, nil
}
