package preload_go

import (
	"errors"
	"fmt"
	"github.com/docker/docker/client"
	"io"
	"os"

	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

// LibraryConfig holds the library config
type LibraryConfig struct {
	OverrideEnvVars bool `yaml:"-"`       // don't include in output
	Version         int  `yaml:"version"` //config schema version, not config version

	Tracing        *bool `yaml:"tracing_enabled"`
	LogInjection   *bool `yaml:"log_injection_enabled"`
	HealthMetrics  *bool `yaml:"health_metrics_enabled"`
	RuntimeMetrics *bool `yaml:"runtime_metrics_enabled"`

	TracingSamplingRate            *float64                        `yaml:"tracing_sampling_rate"`
	TracingRateLimit               *int                            `yaml:"tracing_rate_limit"`
	TracingTags                    []string                        `yaml:"tracing_tags"`
	TracingServiceMapping          []TracingServiceMapEntry        `yaml:"tracing_service_mapping"`
	TracingAgentTimeout            *int                            `yaml:"tracing_agent_timeout"`
	TracingHeaderTags              []TracingHeaderTagEntry         `yaml:"tracing_header_tags"`
	TracingPartialFlushMinSpans    *int                            `yaml:"tracing_partial_flush_min_spans"`
	TracingDebug                   *bool                           `yaml:"tracing_debug"`
	TracingLogLevel                *string                         `yaml:"tracing_log_level"`
	TracingMethods                 []string                        `yaml:"tracing_methods"`
	TracingPropagationStyleInject  []string                        `yaml:"tracing_propagation_style_inject"`
	TracingPropagationStyleExtract []string                        `yaml:"tracing_propagation_style_extract"`
	AdditionalEnvironmentVariables []AdditionalEnvironmentVariable `yaml:"additional_environment_variables"`
}

const (
	maxFileSize             = 100 * 1024 // 100K
	LegacyLibraryConfigPath = "/etc/datadog-agent/inject/tracer.yaml"
)

type NamedConfig struct {
	Name   string            `yaml:"name"`
	Config ProcLibraryConfig `yaml:"config"`
}

type AdditionalEnvironmentVariable struct {
	Key   string `yaml:"key" json:"key"`
	Value string `yaml:"value" json:"value"`
}

type TracingHeaderTagEntry struct {
	Header  string `yaml:"header" json:"header"`
	TagName string `yaml:"tag_name" json:"tag_name"`
}

type TracingServiceMapEntry struct {
	FromKey string `yaml:"from_key" json:"from_key"`
	ToName  string `yaml:"to_name" json:"to_name"`
}

const (
	dockerRuncExecutableName = "docker-runc"
	runcExecutableName       = "runc"
)

type InjectionConfig struct {
	// Shared injections settings across host and docker injection
	// Log level to use
	LogLevel string `yaml:"log_level"`
	// Output path for logs
	OutputPaths []string `yaml:"output_paths"`
	// DD_ENV setting to apply if not already set on a process/container
	Env string `yaml:"env"`
	// User defined ignored processes to not attempt to inject into
	IgnoredProcesses []string `yaml:"ignored_processes"`
	// User defined ignored arguments to not attempt to inject into
	IgnoredArguments IgnoredArguments `yaml:"ignored_arguments"`

	// Docker injection settings
	// Runtimes defines the candidates for the low-level runtime
	DockerRuntimes []string `yaml:"-"`
	// Host is the location of the docker.socket (if not specified, defaults to client.DefaultDockerHost)
	DockerHost string `yaml:"-"`

	// Path to the installer package
	InstallerPackagePath string `yaml:"-"`
	// Path to the deb/rpm package
	DebRpmPackagePath string     `yaml:"-"`
	FindFile          FileFinder `yaml:"-"`
}

func getDefaultConfig() InjectionConfig {
	dockerHost := client.DefaultDockerHost
	if envHost, ok := os.LookupEnv("DOCKER_HOST"); ok {
		dockerHost = envHost
	}

	return InjectionConfig{
		LogLevel:    "debug", // TODO: change back to "off"
		OutputPaths: []string{"stderr"},
		Env:         "",

		InstallerPackagePath: DatadogInstallerBase,
		DebRpmPackagePath:    DebRPMLibraryPath,
		FindFile:             findFile,

		DockerRuntimes: []string{
			dockerRuncExecutableName,
			runcExecutableName,
		},
		DockerHost: dockerHost,
	}
}

func GetConfig(path string) InjectionConfig {
	cfg := getDefaultConfig()
	f, err := os.Open(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "error finding config: %v\n", err)
		}
		return cfg
	}
	defer f.Close()
	err = yaml.NewDecoder(f).Decode(&cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
	}
	return cfg
}

func GetLegacyLibraryConfig(logger *zap.Logger) *LibraryConfig {
	var data []byte
	data, err := readFile(LegacyLibraryConfigPath)
	if err != nil {
		return nil
	}
	if data == nil {
		return nil
	}
	logger.Warn("using legacy library config file", zap.Error(err))
	c, err := yamlProcessor(data)
	if err != nil {
		logger.Error("error processing library config", zap.Error(err))
		return nil
	}
	return &c
}

func readFile(fullPath string) ([]byte, error) {
	f, err := os.Open(fullPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := io.LimitReader(f, maxFileSize)
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func yamlProcessor(data []byte) (LibraryConfig, error) {
	config := LibraryConfig{
		OverrideEnvVars: true,
	}
	err := yaml.Unmarshal(data, &config)
	return config, err
}
