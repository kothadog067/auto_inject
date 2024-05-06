package preload_go

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// These are vars and not consts because BaseApmPath is overridden as a build flag,
// as the Datadog Installer installs this package in a different location.
var (
	BaseApmPath          string = "/opt/datadog/apm"
	BinaryInstallPath    string = BaseApmPath + "/inject"
	LibrariesInstallBase string = BaseApmPath + "/library"
	UnixDomainSocketPath string = resolveAPMSocketPath()
	DogstatsDSocketPath  string = resolvedDogstatsdPath()
)

const (
	DatadogInstallerBase string = "/opt/datadog-packages"
	DefaultDSocketPath   string = "/var/run/datadog/dsd.socket"
)

func init() {
	UnixDomainSocketPath = resolveAPMSocketPath()
}

func resolveAPMSocketPath() string {
	// socket path will now be defined in /etc/environment by the install script & installer
	// if it is not defined, we will default to the old behavior
	apm_socket := os.Getenv("DD_APM_RECEIVER_SOCKET")
	if apm_socket != "" {
		return apm_socket
	}
	return filepath.Join(BinaryInstallPath, "/run/apm.socket")
}

func resolvedDogstatsdPath() string {
	// socket path will now be defined in /etc/environment by the install script & installer
	// if it is not defined, we will default to the old behavior
	dsd_socket := os.Getenv("DD_DOGSTATSD_SOCKET")
	if dsd_socket != "" {
		return dsd_socket
	}
	return filepath.Join(BinaryInstallPath, "/run/apm.socket")
}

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

var (
	FalseFlags = map[string]bool{
		"n":     true,
		"false": true,
		"0":     true,
	}
)
