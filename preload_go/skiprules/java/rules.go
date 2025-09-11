//go:build linux

package java

import (
	"strings"
)

const datadogJavaAgent = "dd-java-agent.jar"

// Java-specific ignore arguments
var javaIgnoreArgs = map[string]bool{
	"-version":     true,
	"-Xshare:dump": true,
	"/usr/share/ca-certificates-java/ca-certificates-java.jar": true,
}

// Java tool option environment variables
var javaToolOptionEnvs = map[string]bool{
	"JAVA_TOOL_OPTIONS": true,
	"_JAVA_OPTIONS":     true,
	"JDK_JAVA_OPTIONS":  true,
	"JAVA_OPTIONS":      true,
	"CATALINA_OPTS":     true,
	"JDPA_OPTS":         true,
}

// CheckIgnoreArgs checks if Java process should be ignored based on arguments
func CheckIgnoreArgs(args []string) (bool, string) {
	for _, arg := range args {
		if javaIgnoreArgs[arg] {
			return true, arg
		}
		// Check for existing Datadog agent
		if strings.HasPrefix(arg, "-javaagent:") && strings.Contains(arg, datadogJavaAgent) {
			return true, arg
		}
	}
	return false, ""
}

// CheckToolOptions checks Java environment variables for existing instrumentation
func CheckToolOptions(envs []string) (bool, string) {
	envMap := make(map[string]string)
	for _, env := range envs {
		name, value, found := strings.Cut(env, "=")
		if found {
			envMap[name] = value
		}
	}

	for envName := range javaToolOptionEnvs {
		if value, exists := envMap[envName]; exists {
			if strings.Contains(value, "-javaagent:") && strings.Contains(value, datadogJavaAgent) {
				return true, envName + "=" + value
			}
		}
	}
	return false, ""
}