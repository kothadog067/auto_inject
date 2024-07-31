package preload_go

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"go.uber.org/zap"

	"gopkg.in/yaml.v3"
)

// LibConfigUserEnv holds the library config that is set by the user in the environment
type LibConfigUserEnv struct {
	Service *string
	Env     *string

	TracingEnabled *bool
	LogInjection   *bool
	HealthMetrics  *bool
	RuntimeMetrics *bool

	TracingSamplingRate            *float64
	TracingRateLimit               *int
	TracingTags                    *[]string
	TracingServiceMapping          *[]TracingServiceMapEntry
	TracingAgentTimeout            *int
	TracingHeaderTags              *[]TracingHeaderTagEntry
	TracingPartialFlushMinSpans    *int
	TracingDebug                   *bool
	TracingLogLevel                *string
	TracingMethods                 *[]string
	TracingPropagationStyleInject  *[]string
	TracingPropagationStyleExtract *[]string
}

// LibraryConfig holds the library config
type LibraryConfig struct {
	OverrideEnvVars bool `yaml:"-" json:"-"`             // don't include in output
	Version         int  `yaml:"version" json:"version"` //config schema version, not config version

	TracingEnabled *bool `yaml:"tracing_enabled"`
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

type InjectorConfigFile struct {
	LogLevel          string           `yaml:"log_level"`
	OutputPaths       []string         `yaml:"output_paths"`
	Env               string           `yaml:"env"`
	ConfigSources     string           `yaml:"config_sources"`
	ServiceConfigs    []NamedConfig    `yaml:"service_configs"`
	IgnoredProcesses  []string         `yaml:"ignored_processes"`
	IgnoredArguments  IgnoredArguments `yaml:"ignored_arguments"`
	GenerateDDService bool             `yaml:"generate_dd_service"`
}

func getInjectorDefaultConfig() InjectorConfig {
	return InjectorConfig{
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
		TracingEnabled:                 MakePointer(true),
		LogInjection:                   MakePointer(true),
		HealthMetrics:                  MakePointer(true),
		RuntimeMetrics:                 MakePointer(true),
		TracingTags:                    nil,
		TracingServiceMapping:          nil,
		TracingHeaderTags:              nil,
		AdditionalEnvironmentVariables: nil,
	}
}

func getInjectorFileConfig(path string) InjectorConfigFile {
	var cfg InjectorConfigFile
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

type InjectorConfigEnv struct {
	Debug             string
	LogLevel          string
	OutputPaths       []string
	IgnoredProcesses  []string
	IgnoredArguments  IgnoredArguments
	GenerateDDService bool
}

const (
	debug             = "DD_APM_INSTRUMENTATION_DEBUG"
	outputPaths       = "DD_APM_INSTRUMENTATION_OUTPUT_PATHS"
	ignoredProcesses  = "DD_IGNORED_PROCESSES"
	javaIgnoredArgs   = "DD_JAVA_IGNORED_ARGS"
	dotnetIgnoredArgs = "DD_DOTNET_IGNORED_ARGS"
	nodeIgnoredArgs   = "DD_NODE_IGNORED_ARGS"
	rubyIgnoredArgs   = "DD_RUBY_IGNORED_ARGS"
	pythonIgnoredArgs = "DD_PYTHON_IGNORED_ARGS"
	generateDDService = "DD_GENERATE_DD_SERVICE"
)

func GetEnvConfig() InjectorConfigEnv {
	cfg := InjectorConfigEnv{}

	// if the debug, output paths or ignored processes environment variables are set (most likely
	// because we are running inside a docker container), override what's in the config.
	if val, ok := os.LookupEnv(debug); ok {
		if !FalseFlags[val] {
			cfg.LogLevel = "debug"
		}
	}
	if val, ok := os.LookupEnv(outputPaths); ok {
		cfg.OutputPaths = []string{val}
	}
	if val, ok := os.LookupEnv(ignoredProcesses); ok {
		cfg.IgnoredProcesses = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(javaIgnoredArgs); ok {
		cfg.IgnoredArguments.Java = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(dotnetIgnoredArgs); ok {
		cfg.IgnoredArguments.DotNet = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(nodeIgnoredArgs); ok {
		cfg.IgnoredArguments.Node = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(rubyIgnoredArgs); ok {
		cfg.IgnoredArguments.Ruby = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(pythonIgnoredArgs); ok {
		cfg.IgnoredArguments.Python = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(generateDDService); ok {
		if generate, err := strconv.ParseBool(val); err == nil {
			cfg.GenerateDDService = generate
		}
	}
	return cfg
}

// InjectorConfig holds the configuration for the injector
type InjectorConfig struct {
	LogLevel          string
	OutputPaths       []string
	Env               string
	IgnoredProcesses  []string
	IgnoredArguments  IgnoredArguments
	GenerateDDService bool

	LibraryConfig        LibraryConfig
	InstallerPackagePath string
	DebRpmPackagePath    string
	FindFile             FileFinder
}

func ResolveInjectorConfig(p string) InjectorConfig {
	cfg := getInjectorDefaultConfig()
	fileCfg := getInjectorFileConfig(p)
	if fileCfg.LogLevel != "" {
		cfg.LogLevel = fileCfg.LogLevel
	}
	if len(fileCfg.OutputPaths) > 0 {
		cfg.OutputPaths = fileCfg.OutputPaths
	}
	if fileCfg.Env != "" {
		cfg.Env = fileCfg.Env
	}
	if len(fileCfg.IgnoredProcesses) > 0 {
		cfg.IgnoredProcesses = fileCfg.IgnoredProcesses
	}
	if len(fileCfg.IgnoredArguments.Java) > 0 {
		cfg.IgnoredArguments.Java = fileCfg.IgnoredArguments.Java
	}
	if len(fileCfg.IgnoredArguments.DotNet) > 0 {
		cfg.IgnoredArguments.DotNet = fileCfg.IgnoredArguments.DotNet
	}
	if len(fileCfg.IgnoredArguments.Node) > 0 {
		cfg.IgnoredArguments.Node = fileCfg.IgnoredArguments.Node
	}
	if len(fileCfg.IgnoredArguments.Ruby) > 0 {
		cfg.IgnoredArguments.Ruby = fileCfg.IgnoredArguments.Ruby
	}
	if len(fileCfg.IgnoredArguments.Python) > 0 {
		cfg.IgnoredArguments.Python = fileCfg.IgnoredArguments.Python
	}
	if len(fileCfg.IgnoredArguments.PHP) > 0 {
		cfg.IgnoredArguments.PHP = fileCfg.IgnoredArguments.PHP
	}
	if fileCfg.GenerateDDService {
		cfg.GenerateDDService = fileCfg.GenerateDDService
	}

	// Env vars override config file
	envCfg := GetEnvConfig()
	if envCfg.LogLevel != "" {
		cfg.LogLevel = envCfg.LogLevel
	}
	if len(envCfg.OutputPaths) > 0 {
		cfg.OutputPaths = envCfg.OutputPaths
	}
	if len(envCfg.IgnoredProcesses) > 0 {
		cfg.IgnoredProcesses = envCfg.IgnoredProcesses
	}
	if len(envCfg.IgnoredArguments.Java) > 0 {
		cfg.IgnoredArguments.Java = envCfg.IgnoredArguments.Java
	}
	if len(envCfg.IgnoredArguments.DotNet) > 0 {
		cfg.IgnoredArguments.DotNet = envCfg.IgnoredArguments.DotNet
	}
	if len(envCfg.IgnoredArguments.Node) > 0 {
		cfg.IgnoredArguments.Node = envCfg.IgnoredArguments.Node
	}
	if len(envCfg.IgnoredArguments.Ruby) > 0 {
		cfg.IgnoredArguments.Ruby = envCfg.IgnoredArguments.Ruby
	}
	if len(envCfg.IgnoredArguments.Python) > 0 {
		cfg.IgnoredArguments.Python = envCfg.IgnoredArguments.Python
	}
	if len(envCfg.IgnoredArguments.PHP) > 0 {
		cfg.IgnoredArguments.PHP = envCfg.IgnoredArguments.PHP
	}
	if envCfg.GenerateDDService {
		cfg.GenerateDDService = envCfg.GenerateDDService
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
