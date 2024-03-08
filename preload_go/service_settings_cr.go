package preload_go

import (
	"context"
)

type ServiceEnvConfig struct {
	Service        string `yaml:"service"`
	Env            string `yaml:"env"`
	TracingEnabled bool   `yaml:"tracing_enabled"`
}

type ServiceEnv struct {
	Service string
	Env     string
}

type ServiceSettingsConfigReader struct {
	ServiceSettings map[ServiceEnv]ServiceEnvConfig
	Default         ConfigReader
}

func (sscr ServiceSettingsConfigReader) GetConfig(ctx context.Context, props ConfigProps) (Config, error) {
	out, err := sscr.Default.GetConfig(ctx, props)
	if err != nil {
		return out, err
	}
	if envConfig, ok := sscr.ServiceSettings[ServiceEnv{Service: props.Service, Env: props.Env}]; ok {
		out.Tracing = &envConfig.TracingEnabled
	}
	return out, nil
}
