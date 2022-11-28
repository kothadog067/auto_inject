package preload_go

import (
	"context"
	"errors"
	"gopkg.in/yaml.v3"
	"os"
	"strings"
)

type DocumentConfigReader struct {
	Dir      string
	Filename string
}

// GetConfig pulls the configuration for a service from local disk and applies it to the corresponding Process.
func (dcr DocumentConfigReader) GetConfig(ctx context.Context, env, service string) (Config, error) {
	dir := dcr.Dir
	var err error
	var config Config
	if dir == "" {
		dir, err = os.Getwd()
		if err != nil {
			return config, err
		}
	}
	filename := dcr.Filename
	if filename == "" {
		filename = "dd_config"
	}

	fullPath := dir + string(os.PathSeparator) + filename
	var data []byte
	// if there's already a .json, .yaml, or .yml extension on the filename, load it up and marshal it properly
	if strings.HasSuffix(fullPath, ".json") || strings.HasSuffix(fullPath, ".yml") || strings.HasSuffix(fullPath, ".yaml") {
		data, err = os.ReadFile(fullPath)
		if err != nil {
			return config, err
		}
	} else {
		for _, v := range []string{".json", ".yaml", ".yml"} {
			data, err = os.ReadFile(fullPath + v)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return config, err
			}
			if data != nil {
				break
			}
		}
	}
	if data == nil {
		return config, os.ErrNotExist
	}
	return yamlProcessor(data)
}

func yamlProcessor(data []byte) (Config, error) {
	var config Config
	err := yaml.Unmarshal(data, &config)
	return config, err
}

type Logger interface {
	Log(message string, fields map[string]any)
}

type MultiConfigReader struct {
	Logger Logger
	CRs    []ConfigReader
}

var ErrNoConfig = errors.New("no valid config")

func (mcr MultiConfigReader) GetConfig(ctx context.Context, env, service string) (Config, error) {
	for _, v := range mcr.CRs {
		config, err := v.GetConfig(ctx, env, service)
		// return if there's no error
		if err == nil {
			return config, nil
		}
		// log if there is an error
		mcr.Logger.Log("config failure", map[string]any{"error": err})
	}
	return Config{}, ErrNoConfig
}
