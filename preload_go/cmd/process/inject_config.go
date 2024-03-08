package main

import (
	"errors"
	"os"

	"github.com/datadog/preload_go"

	yamlv2 "gopkg.in/yaml.v2"
)

type TracingEnabledConfig struct {
	TracingEnabled    bool                          `yaml:"tracing_enabled"`
	Env               string                        `yaml:"env"`
	ServiceEnvConfigs []preload_go.ServiceEnvConfig `yaml:"service_env_configs"`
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
