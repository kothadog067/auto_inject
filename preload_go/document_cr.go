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
	Path string
}

const maxFileSize = 100 * 1024 // 100K

// GetConfig pulls the configuration for a service from local disk and applies it to the corresponding Process.
func (dcr DocumentConfigReader) GetConfig(ctx context.Context, env, service string) (Config, error) {
	var fullPath = dcr.Path
	var config Config
	var err error
	if fullPath == "" {
		var dir string
		dir, err = os.Getwd()
		if err != nil {
			return config, err
		}
		fullPath = dir + string(os.PathSeparator) + "dd_config"
	}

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

func BuildConfigReader(location string) ConfigReader {
	parts := strings.Split(location, ";")
	if len(parts) > 1 {
		mcr := MultiConfigReader{}
		for _, v := range parts {
			config := BuildConfigReader(v)
			if config != nil {
				mcr.CRs = append(mcr.CRs, config)
			}
		}
		if len(mcr.CRs) == 0 {
			return nil
		}
		return mcr
	}
	key, url, _ := strings.Cut(parts[0], ":")
	switch key {
	case "REMOTE":
		// not currently supported, just return nil
		// keep separate case for the future
		return nil
	case "OFF":
		return nil
	case "BASIC":
		return DefaultConfigReader{}
	case "BLOB":
		return BucketConfigReader{Url: url}
	case "LOCAL":
		return DocumentConfigReader{
			Path: url,
		}
	default:
		return nil
	}
}
