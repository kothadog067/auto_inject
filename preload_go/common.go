package preload_go

import (
	"bufio"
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
	envFilePath          string = "/etc/environment"
)

const (
	DatadogInstallerBase   string = "/opt/datadog-packages"
	UnixDomainSocketEnvVar string = "DD_APM_RECEIVER_SOCKET"
	DogstatsDSocketEnvVar  string = "DD_DOGSTATSD_SOCKET"
)

func resolveAPMSocketPath() string {
	return resolveSocketPath(
		UnixDomainSocketEnvVar,
		filepath.Join(BinaryInstallPath, "/run/apm.socket"),
	)
}

func resolvedDogstatsdPath() string {
	return resolveSocketPath(
		DogstatsDSocketEnvVar,
		filepath.Join(BinaryInstallPath, "/run/dsd.socket"),
	)
}

func resolveSocketPath(envVar string, defaultPath string) string {
	// Socket path will now be defined in /etc/environment by the
	// install script & installer. It is where the agent reads its env vars by default.
	// If it is not defined either in the env or in the file, we will default to the old behavior
	// Shell env var > /etc/environment > default

	if path := os.Getenv(envVar); path != "" {
		return path
	}
	envFile, err := os.Open(envFilePath)
	if err != nil {
		return defaultPath
	}
	defer envFile.Close()
	fileScanner := bufio.NewScanner(envFile)
	fileScanner.Split(bufio.ScanLines)
	for fileScanner.Scan() {
		line := fileScanner.Text()
		if strings.HasPrefix(line, envVar+"=") {
			return strings.TrimPrefix(line, envVar+"=")
		}
	}
	return defaultPath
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
