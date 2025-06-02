package preload_go

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/yaml.v3"
)

type InjectionConfig struct {
	LogLevel    string   `yaml:"log_level"`
	OutputPaths []string `yaml:"output_paths"`
	Env         string   `yaml:"env"`
}

func getDefaultConfig() InjectionConfig {
	return InjectionConfig{
		LogLevel:    "off",
		OutputPaths: []string{"stderr"},
		Env:         "",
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

func ConfigureLogger(cfg InjectionConfig) (*zap.Logger, error) {
	if strings.EqualFold(cfg.LogLevel, "off") {
		return zap.NewNop(), nil
	}
	logCfg := zap.NewProductionConfig()
	level, err := zapcore.ParseLevel(cfg.LogLevel)
	if err != nil {
		return nil, err
	}
	logCfg.Level = zap.NewAtomicLevelAt(level)
	logCfg.OutputPaths = cfg.OutputPaths
	return logCfg.Build()
}
