package main

import (
	yamlv2 "gopkg.in/yaml.v2"
	"os"
)

var apmTracingFilePath = "/opt/datadog-agent/run/inject_config.yaml"

type serviceEnvConfig struct {
	Service        string `yaml:"service"`
	Env            string `yaml:"env"`
	TracingEnabled bool   `yaml:"tracing_enabled"`
}

type tracingEnabledConfig struct {
	TracingEnabled    bool               `yaml:"tracing_enabled"`
	Env               string             `yaml:"env"`
	ServiceEnvConfigs []serviceEnvConfig `yaml:"service_env_configs"`
}

func LoadConfig() (tracingEnabledConfig, error) {
	var config tracingEnabledConfig
	file, err := os.Open(apmTracingFilePath)
	if err != nil {
		return config, err
	}
	defer file.Close()
	decoder := yamlv2.NewDecoder(file)
	err = decoder.Decode(&config)
	return config, err
}
