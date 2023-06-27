package preload_go

import (
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds the tracer properties managed by Local and Remote Config
type Config struct {
	OverrideEnvVars bool   `yaml:"-" json:"-"`             // don't include in output
	Version         int    `yaml:"version" json:"version"` //config schema version, not config version
	ServiceLanguage string `yaml:"service_language" json:"service_language"`

	Tracing        *bool `yaml:"tracing_enabled" json:"tracing_enabled"`
	LogInjection   *bool `yaml:"log_injection_enabled" json:"log_injection_enabled"`
	HealthMetrics  *bool `yaml:"health_metrics_enabled" json:"health_metrics_enabled"`
	RuntimeMetrics *bool `yaml:"runtime_metrics_enabled" json:"runtime_metrics_enabled"`

	TracingSamplingRate            *float64                        `yaml:"tracing_sampling_rate" json:"tracing_sampling_rate"`
	TracingRateLimit               *int                            `yaml:"tracing_rate_limit" json:"tracing_rate_limit"`
	TracingTags                    []string                        `yaml:"tracing_tags" json:"tracing_tags"`
	TracingServiceMapping          []TracingServiceMapEntry        `yaml:"tracing_service_mapping" json:"tracing_service_mapping"`
	TracingAgentTimeout            *int                            `yaml:"tracing_agent_timeout" json:"tracing_agent_timeout"`
	TracingHeaderTags              []TracingHeaderTagEntry         `yaml:"tracing_header_tags" json:"tracing_header_tags"`
	TracingPartialFlushMinSpans    *int                            `yaml:"tracing_partial_flush_min_spans" json:"tracing_partial_flush_min_spans"`
	TracingDebug                   *bool                           `yaml:"tracing_debug" json:"tracing_debug"`
	TracingLogLevel                *string                         `yaml:"tracing_log_level" json:"tracing_log_level"`
	TracingMethods                 []string                        `yaml:"tracing_methods" json:"tracing_methods"`
	TracingPropagationStyleInject  []string                        `yaml:"tracing_propagation_style_inject" json:"tracing_propagation_style_inject"`
	TracingPropagationStyleExtract []string                        `yaml:"tracing_propagation_style_extract" json:"tracing_propagation_style_extract"`
	AdditionalEnvironmentVariables []AdditionalEnvironmentVariable `yaml:"additional_environment_variables" json:"additional_environment_variables"`
}

type NamedConfig struct {
	Name   string `yaml:"name"`
	Config Config `yaml:"config"`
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

// ConfigFile contains the content and the metadata of a configuration file
type ConfigFile struct {
	Content    []byte
	LastUpdate time.Time
}

// TODO(shevchenko): to be expanded in the future in case there are any
// Datadog specific env variables that we don't want overridden
var blocklistedVars = map[string]struct{}{}

// ToConfig parses the content of the config file
func (cf ConfigFile) ToConfig() (Config, error) {
	config := Config{
		OverrideEnvVars: true,
	}
	err := yaml.Unmarshal(cf.Content, &config)
	if err != nil {
		return Config{}, err
	}
	config.AdditionalEnvironmentVariables = excludeBlockListed(config.AdditionalEnvironmentVariables)
	return config, nil
}

func excludeBlockListed(vars []AdditionalEnvironmentVariable) []AdditionalEnvironmentVariable {
	if len(vars) == 0 {
		return vars
	}
	addVars := make([]AdditionalEnvironmentVariable, 0, len(vars))
	for _, env := range vars {
		if !strings.HasPrefix(env.Key, "DD_") {
			continue
		}
		if _, ok := blocklistedVars[env.Key]; ok {
			continue
		}
		addVars = append(addVars, env)
	}
	return addVars
}
