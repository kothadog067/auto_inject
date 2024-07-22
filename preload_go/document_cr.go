package preload_go

import (
	"context"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

type DocumentConfigReader struct {
	Path string
}

const maxFileSize = 100 * 1024 // 100K

// GetConfig pulls the configuration for a service from local disk and applies it to the corresponding Process.
func (dcr DocumentConfigReader) GetConfig(ctx context.Context, props ConfigProps) (LibraryConfig, error) {
	var config LibraryConfig
	fullPath := dcr.Path

	var data []byte
	data, err := readFile(fullPath)
	if err != nil {
		return config, err
	}
	if data == nil {
		return config, os.ErrNotExist
	}
	return yamlProcessor(data)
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
	config := LibraryConfig{
		OverrideEnvVars: true,
	}
	err := yaml.Unmarshal(data, &config)
	return config, err
}

func BuildConfigReader(location string) ConfigReader {
	return DocumentConfigReader{
		Path: location,
	}
}
