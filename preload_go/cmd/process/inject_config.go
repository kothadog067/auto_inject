package main

import (
	yamlv2 "gopkg.in/yaml.v2"
	"os"
)

type ServiceEnvConfig struct {
	Service        string `yaml:"service"`
	Env            string `yaml:"env"`
	TracingEnabled bool   `yaml:"tracing_enabled"`
}

type TracingEnabledConfig struct {
	TracingEnabled    bool               `yaml:"tracing_enabled"`
	Env               string             `yaml:"env"`
	ServiceEnvConfigs []ServiceEnvConfig `yaml:"service_env_configs"`
}

func LoadConfig(cfgLocation string) (TracingEnabledConfig, error) {
	var config TracingEnabledConfig
	file, err := os.Open(apmTracingFilePath)
	if err != nil {
		return config, err
	}
	defer file.Close()
	decoder := yamlv2.NewDecoder(file)
	err = decoder.Decode(&config)
	return config, err
}
