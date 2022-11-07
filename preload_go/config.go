package preload_go

import (
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the configuration of the libraries
// The config format and structure haven't been decided yet.
// This is just an example, it supposes that the file format is Yaml and the config structure is flat
// TODO: Update this struct once we agree on the config structure
type Config struct {
	TracingEnabled   bool     `yaml:"tracing_enabled"`
	Language         string   `yaml:"language"`
	LogsInjection    bool     `yaml:"log_injection_enabled"`
	TraceSampleRate  *float64 `yaml:"sampling_rate"`
	ProfilingEnabled bool     `yaml:"profiling_enabled"`

	/*
		TraceSampleRate       string `yaml:"trace_sample_rate,omitempty"`
		TraceSamplingRules    string `yaml:"trace_sampling_rules,omitempty"`
		TraceRateLimit        string `yaml:"trace_rate_limits,omitempty"`
		RuntimeMetricsEnabled string `yaml:"runtime_metrics_enabled,omitempty"`
		LogsInjection         string `yaml:"logs_injection,omitempty"`
		ProfilingEnabled      string `yaml:"profiling_enabled,omitempty"`
		Tags                  string `yaml:"tags,omitempty"`
		ServiceMapping        string `yaml:"service_mapping,omitempty"`
		TraceDebug            string `yaml:"trace_debug,omitempty"`
		TraceLogLevel         string `yaml:"trace_log_level,omitempty"`
	*/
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
