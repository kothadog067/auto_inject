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
	UnixDomainSocketPath string
	DogstatsDSocketPath  string
	envFilePath          string = "/var/run/datadog/installer/environment"
)

const (
	DatadogInstallerBase   string = "/opt/datadog-packages"
	UnixDomainSocketEnvVar string = "DD_APM_RECEIVER_SOCKET"
	DogstatsDSocketEnvVar  string = "DD_DOGSTATSD_SOCKET"
)

func init() {
	UnixDomainSocketPath, DogstatsDSocketPath = resolveSocketPaths()
}

func resolveSocketPaths() (string, string) {
	// Socket path will now be defined in /var/run/datadog/installer/environment by the
	// install script & installer. It is where the agent reads its env vars by default.
	// If it is not defined either in the env or in the file, we will default to the old behavior
	// Shell env var > /var/run/datadog/installer/environment > default

	// Default values
	unixDomainSocketPath := filepath.Join(BinaryInstallPath, "/run/apm.socket")
	dogstatsdSocketPath := filepath.Join(BinaryInstallPath, "/run/dsd.socket")

	// Shell env vars
	envsSet := map[string]bool{}
	if path := os.Getenv(UnixDomainSocketEnvVar); validateSocketPath(path) {
		unixDomainSocketPath = path
		envsSet[UnixDomainSocketEnvVar] = true
	}
	if path := os.Getenv(DogstatsDSocketEnvVar); validateSocketPath(path) {
		dogstatsdSocketPath = path
		envsSet[DogstatsDSocketEnvVar] = true
	}
	if len(envsSet) == 2 {
		// Don't bother reading the file if both env vars are set
		return unixDomainSocketPath, dogstatsdSocketPath
	}

	// /var/run/datadog/installer/environment file
	envFile, err := os.Open(envFilePath)
	if err != nil {
		return unixDomainSocketPath, dogstatsdSocketPath
	}
	defer envFile.Close()
	fileScanner := bufio.NewScanner(envFile)
	fileScanner.Split(bufio.ScanLines)
	for fileScanner.Scan() {
		line := strings.Split(strings.TrimSpace(fileScanner.Text()), "=")
		if len(line) < 2 {
			continue
		}
		key := line[0]
		value := strings.Join(line[1:], "=")

		if strings.TrimSpace(key) == UnixDomainSocketEnvVar &&
			!envsSet[UnixDomainSocketEnvVar] &&
			validateSocketPath(value) {
			unixDomainSocketPath = value
		} else if strings.TrimSpace(key) == DogstatsDSocketEnvVar &&
			!envsSet[DogstatsDSocketEnvVar] &&
			validateSocketPath(value) {
			dogstatsdSocketPath = value
		}
	}
	return unixDomainSocketPath, dogstatsdSocketPath
}

func validateSocketPath(path string) bool {
	return strings.HasPrefix(path, "/") && strings.HasSuffix(path, ".socket")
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

// MakePointer returns a pointer to the provided value. This implementation is deprecated
// and should be replaced with pointer.Make(). It remains in the current code to reduce the
// noise in the PR but will be removed in a subsequent PR.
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
