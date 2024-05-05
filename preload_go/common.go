package preload_go

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// These are vars and not consts because BaseApmPath is overridden as a build flag,
// as the Datadog Installer installs this package in a different location.
var (
	BaseApmPath          string = "/opt/datadog/apm"
	BinaryInstallPath    string = BaseApmPath + "/inject"
	LibrariesInstallBase string = BaseApmPath + "/library"
	UnixDomainSocketPath string
	DogstatsDSocketPath  string = BinaryInstallPath + "/run/dsd.socket"

	APMSocketVarRun     string = "/var/run/datadog/apm.socket"
	APMSocketDatadogAPM string = "/opt/datadog/apm/inject/run/apm.socket"
	AgentConfigPath     string = "/etc/datadog-agent/datadog.yaml"
)

const (
	DatadogInstallerBase string = "/opt/datadog-packages"
	DefaultDSocketPath   string = "/var/run/datadog/dsd.socket"
)

func init() {
	UnixDomainSocketPath = resolveAPMSocketPath()
}

func resolveAPMSocketPath() string {
	if fileExists(APMSocketVarRun) {
		return APMSocketVarRun
	}
	if fileExists(APMSocketDatadogAPM) {
		return APMSocketDatadogAPM
	}
	if configuredSocket, ok := getConfiguredSocket(); ok {
		return configuredSocket
	}
	// TODO move fallback to /var/run/datadog/apm.socket once migration to OCI is done
	return BinaryInstallPath + "/run/apm.socket"
}

func getConfiguredSocket() (string, bool) {
	if !fileExists(AgentConfigPath) {
		return "", false
	}
	rawCfg, err := os.ReadFile(AgentConfigPath)
	if err != nil {
		return "", false
	}
	var cfg AgentConfig
	if err := yaml.Unmarshal(rawCfg, &cfg); err != nil {
		return "", false
	}
	if cfg.APMConfig.ReceiverSocket == "" {
		return "", false
	}
	return cfg.APMConfig.ReceiverSocket, true
}

type AgentConfig struct {
	APMConfig       APMConfig `yaml:"apm_config"`
	UseDogstatsd    bool      `yaml:"use_dogstatsd"`
	DogstatsdSocket string    `yaml:"dogstatsd_socket"`
}

type APMConfig struct {
	ReceiverSocket string `yaml:"receiver_socket"`
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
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
