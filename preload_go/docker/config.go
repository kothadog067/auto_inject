package docker

import (
	"os"

	"github.com/datadog/preload_go"

	"github.com/docker/docker/client"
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
	// Env is the environment (analog of DD_ENV)
	Env string `yaml:"env"`
	// Host is the location of the docker.socket (if not specified, defaults to client.DefaultDockerHost)
	Host string `yaml:"-"`
	// ImageConfigs provide configurations for multiple images. The Name is one of:
	//
	//  - the full name of an image with version
	//  - the full name of an image without version
	//  - the short name of an image with version
	//  - the short name of an image without version
	//
	// An image that doesn't match any list configuration uses the default config.
	ImageConfigs []preload_go.NamedConfig `yaml:"image_configs"`

	// GenerateDDService indicates whether the injection library should generate a DD service
	// name if the DD_SERVICE environment variable is unset.
	GenerateDDService bool `yaml:"generate_dd_service"`

	preload_go.LibraryConfigFile `yaml:"-"`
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
		Host:              dockerHost,
		GenerateDDService: true,
	}
}
