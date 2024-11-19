package preload_go

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"go.uber.org/zap/zapcore"

	"go.uber.org/zap"

	"gopkg.in/yaml.v3"
)

// LibraryConfig holds the tracer properties managed by Local LibraryConfig
type LibraryConfig struct {
	AdditionalEnvironmentVariables []AdditionalEnvironmentVariable `yaml:"additional_environment_variables"`
}

const (
	maxFileSize             = 100 * 1024 // 100K
	LegacyLibraryConfigPath = "/etc/datadog-agent/inject/tracer.yaml"
)

type AdditionalEnvironmentVariable struct {
	Key   string `yaml:"key" json:"key"`
	Value string `yaml:"value" json:"value"`
}

type InjectionConfig struct {
	LibraryConfig     LibraryConfig    `yaml:"-"`
	LogLevel          string           `yaml:"log_level"`
	OutputPaths       []string         `yaml:"output_paths"`
	Env               string           `yaml:"env"`
	GenerateDDService bool             `yaml:"generate_dd_service"`
	IgnoredProcesses  []string         `yaml:"ignored_processes"`
	IgnoredArguments  IgnoredArguments `yaml:"ignored_arguments"`
}

func getDefaultConfig() InjectionConfig {
	return InjectionConfig{
		LogLevel:          "off",
		OutputPaths:       []string{"stderr"},
		Env:               "",
		GenerateDDService: true,
	}
}

func getDefaultLibraryConfig() LibraryConfig {
	return LibraryConfig{
		AdditionalEnvironmentVariables: nil,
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
	var config LibraryConfig
	err := yaml.Unmarshal(data, &config)
	return config, err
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

func (c LibraryConfig) Build() ([]string, error) {
	var out []string
	for _, v := range c.AdditionalEnvironmentVariables {
		out = append(out, fmt.Sprintf("%s=%s", v.Key, v.Value))
	}

	return out, nil
}
