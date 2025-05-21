package common

import (
	"fmt"
	"strings"
)

// These are vars and not consts because BaseApmPath is overridden as a build flag,
// as the Datadog Installer installs this package in a different location.
var (
	BaseApmPath          string = "/opt/datadog/apm"
	BinaryInstallPath    string = BaseApmPath + "/inject"
	DebRPMBasePath       string = "/opt/datadog/apm"
	DebRPMLibraryPath    string = DebRPMBasePath + "/library"
	DatadogInstallerBase string = "/opt/datadog-packages"
)

const (
	SocketDirectory                 string = "/var/run/datadog"
	ApplicationMonitoringLocalPath  string = "/etc/datadog-agent/application_monitoring.yaml"
	ApplicationMonitoringRemotePath string = "/etc/datadog-agent/managed/datadog-agent/stable/application_monitoring.yaml"
)

// mergeMaps merges two maps, the values in the second map take precedence in case the same keys exist in both maps.
func mergeEnvs(old, new map[string]string) map[string]string {
	for k, v := range new {
		old[k] = v
	}
	return old
}

func envSliceToMap(envs []string) map[string]string {
	m := make(map[string]string, len(envs))
	for _, env := range envs {
		if i := strings.Index(env, "="); i >= 0 {
			m[env[:i]] = env[i+1:]
		}
	}
	return m
}

func envMapToSlice(envs map[string]string) []string {
	s := make([]string, 0, len(envs))
	for k, v := range envs {
		s = append(s, fmt.Sprintf("%s=%s", k, v))
	}
	return s
}

func MakePointer[T any](t T) *T {
	return &t
}

var FalseFlags = map[string]bool{
	"n":     true,
	"false": true,
	"0":     true,
}
