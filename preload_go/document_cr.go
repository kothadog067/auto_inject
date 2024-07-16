package preload_go

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/jonbodner/multierr"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

type DocumentConfigReader struct {
	Path string
}

const maxFileSize = 100 * 1024 // 100K

// GetConfig pulls the configuration for a service from local disk and applies it to the corresponding Process.
func (dcr DocumentConfigReader) GetConfig(ctx context.Context, props ConfigProps) (LibraryConfig, error) {
	var config LibraryConfig
	fullPath, err := dcr.ConfigPath(props)
	if err != nil {
		return config, err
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

func (dcr DocumentConfigReader) ConfigPath(props ConfigProps) (string, error) {
	var fullPath = dcr.Path
	var err error
	if fullPath == "" {
		var dir string
		dir, err = os.Getwd()
		if err != nil {
			return "", err
		}
		fullPath = dir + string(os.PathSeparator) + "dd_config"
	}

	// do variable substitution
	fullPath = strings.ReplaceAll(fullPath, "{env}", props.Env)
	fullPath = strings.ReplaceAll(fullPath, "{service}", props.ServiceProps.ConfigKey)
	fullPath = strings.ReplaceAll(fullPath, "{version}", props.Version)
	return fullPath, nil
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

type MultiConfigReader struct {
	CRs []ConfigReader
}

var ErrNoConfig = errors.New("no valid config")

func (mcr MultiConfigReader) GetConfig(ctx context.Context, props ConfigProps) (LibraryConfig, error) {
	var me error
	for _, v := range mcr.CRs {
		config, err := v.GetConfig(ctx, props)
		// return if there's no error
		if err == nil {
			return config, nil
		}
		me = multierr.Append(me, err)
	}
	me = multierr.Append(me, ErrNoConfig)
	return LibraryConfig{}, me
}

func (mcr MultiConfigReader) ConfigPaths(props ConfigProps) ([]string, error) {
	var out []string
	for _, v := range mcr.CRs {
		if dcr, ok := v.(DocumentConfigReader); ok {
			path, err := dcr.ConfigPath(props)
			if err != nil {
				return nil, err
			}
			out = append(out, path)
		}
	}
	return out, nil
}

func BuildConfigReader(logger *zap.Logger, location string) ConfigReader {
	logger.Debug("parsing config", zap.String("config_string", location))
	parts := strings.Split(location, ";")
	if len(parts) > 1 {
		mcr := MultiConfigReader{}
		for _, v := range parts {
			config := BuildConfigReader(logger, v)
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
	switch strings.ToUpper(key) {
	case "REMOTE":
		logger.Debug("remote is currently unimplemented")
		// not currently supported, just return nil
		// keep separate case for the future
		return nil
	case "OFF":
		logger.Debug("disabled config found")
		return nil
	case "BASIC":
		logger.Debug("basic config found")
		return DefaultConfigReader{}
	case "BLOB":
		logger.Debug("blob config found", zap.String("url", url))
		return BucketConfigReader{Url: url}
	case "LOCAL":
		logger.Debug("local config found", zap.String("path", url))
		return DocumentConfigReader{
			Path: url,
		}
	default:
		logger.Debug("invalid config found", zap.String("config_name", key))
		return nil
	}
}
