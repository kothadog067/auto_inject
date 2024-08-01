package preload_go

import (
	"errors"
	"fmt"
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

type InjectionConfig struct {
	LogLevel             string           `yaml:"log_level"`
	OutputPaths          []string         `yaml:"output_paths"`
	Env                  string           `yaml:"env"`
	ConfigSources        string           `yaml:"config_sources"`
	ServiceConfigs       []NamedConfig    `yaml:"service_configs"`
	IgnoredProcesses     []string         `yaml:"ignored_processes"`
	IgnoredArguments     IgnoredArguments `yaml:"ignored_arguments"`
	GenerateDDService    bool             `yaml:"generate_dd_service"`
	InstallerPackagePath string           `yaml:"-"`
	DebRpmPackagePath    string           `yaml:"-"`
	FindFile             FileFinder       `yaml:"-"`
	LibraryConfig        LibraryConfig    `yaml:"-"`
}

func getDefaultConfig() InjectionConfig {
	return InjectionConfig{
		LogLevel:          "off",
		OutputPaths:       []string{"stderr"},
		Env:               "",
		GenerateDDService: true,

		InstallerPackagePath: DatadogInstallerBase,
		DebRpmPackagePath:    DebRPMLibraryPath,
		FindFile:             findFile,
	}
}

func getDefaultLibraryConfig() LibraryConfig {
	return LibraryConfig{
		Version:                        1,
		Tracing:                        MakePointer(true),
		LogInjection:                   MakePointer(true),
		HealthMetrics:                  MakePointer(true),
		RuntimeMetrics:                 MakePointer(true),
		TracingTags:                    nil,
		TracingServiceMapping:          nil,
		TracingHeaderTags:              nil,
		AdditionalEnvironmentVariables: nil,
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

func GetLegacyLibraryConfig(logger *zap.Logger) LibraryConfig {
	config := getDefaultLibraryConfig()
	var data []byte
	data, err := readFile(LegacyLibraryConfigPath)
	if err != nil {
		return config
	}
	if data == nil {
		return config
	}
	logger.Warn("using legacy library config file", zap.Error(err))
	c, err := yamlProcessor(data)
	if err != nil {
		logger.Error("error processing library config", zap.Error(err))
		return config
	}
	return c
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
