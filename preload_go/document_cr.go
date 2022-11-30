package preload_go

import (
	"context"
	"errors"
	"github.com/jonbodner/multierr"
	"gopkg.in/yaml.v3"
	"io"
	"os"
	"strings"
)

type DocumentConfigReader struct {
	Dir      string
	Filename string
}

const maxFileSize = 100 * 1024 // 100K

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
		var err error
		data, err = readFile(fullPath)
		if err != nil {
			return config, err
		}
	} else {
		for _, v := range []string{".json", ".yaml", ".yml"} {
			data, err = readFile(fullPath + v)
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

func yamlProcessor(data []byte) (Config, error) {
	var config Config
	err := yaml.Unmarshal(data, &config)
	return config, err
}

type MultiConfigReader struct {
	CRs []ConfigReader
}

var ErrNoConfig = errors.New("no valid config")

func (mcr MultiConfigReader) GetConfig(ctx context.Context, env, service string) (Config, error) {
	var me error
	for _, v := range mcr.CRs {
		config, err := v.GetConfig(ctx, env, service)
		// return if there's no error
		if err == nil {
			return config, nil
		}
		me = multierr.Append(me, err)
	}
	me = multierr.Append(me, ErrNoConfig)
	return Config{}, me
}
