//go:build linux

package dotnet

import (
	"strings"
)

const dotnetInstrumentationMarker = "Datadog.Trace.ClrProfiler.Native"

// .NET subcommands to ignore
var dotnetIgnoreSubcommands = map[string]bool{
	"build":   true,
	"clean":   true,
	"restore": true,
	"publish": true,
}

// CheckBareCommand checks if it's a bare "dotnet" command
func CheckBareCommand(args []string) bool {
	return len(args) == 1 && args[0] == "dotnet"
}

// CheckIgnoreSubcommand checks if dotnet subcommand should be ignored
func CheckIgnoreSubcommand(args []string) (bool, string) {
	if len(args) > 1 {
		subcommand := args[1]
		if dotnetIgnoreSubcommands[subcommand] {
			return true, subcommand
		}
	}
	return false, ""
}

// CheckProfilerEnvVars checks for existing .NET profiler environment variables
func CheckProfilerEnvVars(envs []string) bool {
	foundFlags := 0
	for _, env := range envs {
		if strings.HasPrefix(env, "CORECLR_PROFILER_PATH") {
			foundFlags |= 1
		}
		if env == "CORECLR_ENABLE_PROFILING=1" {
			foundFlags |= 2
		}
	}
	return foundFlags == 3
}

// GetInstrumentationMarker returns the .NET instrumentation marker string
func GetInstrumentationMarker() string {
	return dotnetInstrumentationMarker
}