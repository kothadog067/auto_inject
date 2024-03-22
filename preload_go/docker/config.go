package docker

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/datadog/preload_go"

	"github.com/docker/docker/client"

	"gopkg.in/yaml.v3"
)

const (
	dockerRuncExecutableName = "docker-runc"
	runcExecutableName       = "runc"
)

// Config stores the config options for the Datadog Container Runtime
type Config struct {
	// LogLevel defines the logging level for the application
	LogLevel string `yaml:"log_level"`
	// Runtimes defines the candidates for the low-level runtime
	Runtimes []string `yaml:"runtimes"`
	// OutputPaths defines the places where logs are written. Can be specified as "stdout", "stderr", or a file path (absolute or relative)
	OutputPaths []string `yaml:"output_paths"`
	// ConfigSources holds the ordered list of from where configurations can be loaded
	ConfigSources string `yaml:"config_sources"`
	// Env is the environment (analog of DD_ENV)
	Env string `yaml:"env"`
	// Host is the location of the docker.socket (if not specified, defaults to client.DefaultDockerHost)
	Host string `yaml:"docker_socket"`
	// ImageConfigs provide configurations for multiple images. The Name is one of:
	//
	//  - the full name of an image with version
	//  - the full name of an image without version
	//  - the short name of an image with version
	//  - the short name of an image without version
	//
	// An image that doesn't match any list configuration uses ConfigSources for its config.
	ImageConfigs []preload_go.NamedConfig `yaml:"image_configs"`

	// GenerateDDService indicates whether the injection library should generate a DD service
	// name if the DD_SERVICE environment variable is unset.
	GenerateDDService bool `yaml:"generate_dd_service"`
}

// GetDefaultConfig defines the default values for the config
func GetDefaultConfig() Config {
	dockerHost := client.DefaultDockerHost
	if envHost, ok := os.LookupEnv("DOCKER_HOST"); ok {
		dockerHost = envHost
	}
	return Config{
		LogLevel:    "info",
		OutputPaths: []string{"stderr"},
		Runtimes: []string{
			dockerRuncExecutableName,
			runcExecutableName,
		},
		ConfigSources:     "BASIC",
		Host:              dockerHost,
		GenerateDDService: true,
	}
}

func GetConfig(location string) Config {
	cfg := GetDefaultConfig()
	// load from config file located in /etc/datadog-agent/inject/docker_config.yaml
	f, err := os.Open(location)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "error finding autoinject config: %v\n", err)
		}
		return cfg
	}
	defer f.Close()
	err = yaml.NewDecoder(f).Decode(&cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading autoinject config: %v\n", err)
	}
	// check host make sure it starts with unix:// or tcp://
	if !strings.HasPrefix(cfg.Host, "unix:") && !strings.HasPrefix(cfg.Host, "tcp://") {
		for {
			newHost := strings.TrimPrefix(cfg.Host, "/")
			if newHost == cfg.Host {
				break
			}
			cfg.Host = newHost
		}
		cfg.Host = "unix:///" + cfg.Host
	}
	return cfg
}
