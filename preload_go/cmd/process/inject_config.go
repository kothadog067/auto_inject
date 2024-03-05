package main

import (
	"errors"
	"os"

	yamlv2 "gopkg.in/yaml.v2"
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
	file, err := os.Open(cfgLocation)
	if err != nil {
		// if the file doesn't exist, just carry on
		if errors.Is(err, os.ErrNotExist) {
			return config, nil
		}
		return config, err
	}
	defer file.Close()
	decoder := yamlv2.NewDecoder(file)
	err = decoder.Decode(&config)
	return config, err
}
