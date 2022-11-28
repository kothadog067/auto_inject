package preload_go

import (
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds the tracer properties managed by Local and Remote Config
type Config struct {
	Version         int    `yaml:"version" json:"version"` //config schema version, not config version
	ServiceLanguage string `yaml:"service_language" json:"service_language"`

	Tracing        *bool `yaml:"tracing_enabled" json:"tracing_enabled"`
	LogInjection   *bool `yaml:"log_injection_enabled" json:"log_injection_enabled"`
	HealthMetrics  *bool `yaml:"health_metrics_enabled" json:"health_metrics_enabled"`
	RuntimeMetrics *bool `yaml:"runtime_metrics_enabled" json:"runtime_metrics_enabled"`

	TracingSamplingRate         *float64                 `yaml:"tracing_sampling_rate" json:"tracing_sampling_rate"`
	TracingRateLimit            *int                     `yaml:"tracing_rate_limit" json:"tracing_rate_limit"`
	TracingTags                 []string                 `yaml:"tracing_tags" json:"tracing_tags"`
	TracingServiceMapping       []TracingServiceMapEntry `yaml:"tracing_service_mapping" json:"tracing_service_mapping"`
	TracingAgentTimeout         *int                     `yaml:"tracing_agent_timeout" json:"tracing_agent_timeout"`
	TracingHeaderTags           []TracingHeaderTagEntry  `yaml:"tracing_header_tags" json:"tracing_header_tags"`
	TracingPartialFlushMinSpans *int                     `yaml:"tracing_partial_flush_min_spans" json:"tracing_partial_flush_min_spans"`
	TracingDebug                *bool                    `yaml:"tracing_debug" json:"tracing_debug"`
	TracingLogLevel             *string                  `yaml:"tracing_log_level" json:"tracing_log_level"`

	AdditionalEnvironmentVariables []AdditionalEnvironmentVariable `yaml:"additional_environment_variables" json:"additional_environment_variables"`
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

// ToConfig parses the content of the config file
func (cf ConfigFile) ToConfig() (Config, error) {
	config := Config{}
	err := yaml.Unmarshal(cf.Content, &config)
	return config, err
}
