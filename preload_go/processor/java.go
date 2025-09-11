//go:build linux

package processor

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/inject"
	"github.com/datadog/preload_go/skiprules/java"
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
	// Check ignore args using centralized rules
	if isIgnored, _ := java.CheckIgnoreArgs(args); isIgnored {
		return IgnoreTypeBuiltinArg
	}
	
	// Check environment variables for existing instrumentation
	if isIgnored, _ := java.CheckToolOptions(envs); isIgnored {
		return IgnoreTypeAlreadyInstrumented
	}
	
	return IgnoreTypeNone
}

const datadogJavaAgent = "dd-java-agent.jar"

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
	location := j.InstallationLocation()
	jAgentPath := filepath.Join(location, datadogJavaAgent)
	if _, err := os.Stat(jAgentPath); err != nil {
		return nil, SkipLanguageSupportError{ReasonTag: "java_agent_missing", Reason: err.Error()}
	}
	envVars, err := env.Merged(pi.Envs, []env.ValMerge{
		{
			Name: "JAVA_TOOL_OPTIONS",
			// having dd_crash_uploader.sh in path argument of -XX:OnError will trigger the automatic generation of the crash upload script
			// having dd_ome_notifier.sh in path argument of -XX:OnOutOfMemory error will trigger generation of OOME notifier script
			Val:    fmt.Sprintf("-javaagent:%s -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %%p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %%p\"", jAgentPath),
			Sep:    " ",
			MaxLen: 1024,
		},
	})
	if err != nil {
		return nil, SkipLanguageSupportError{ReasonTag: "env_var_too_long", Reason: err.Error()}
	}

	return envVars, nil
}
