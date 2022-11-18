package docker

import (
	"os"
	"strings"
)

const (
	dockerRuncExecutableName = "docker-runc"
	runcExecutableName       = "runc"
)

type configOpt func(*Config)

// Config stores the config options for the Datadog Container Runtime
type Config struct {
	// AutoInstrument specifies whether the shim should do anything. False == just call runc
	AutoInstrument bool
	// LogLevel defines the logging level for the application
	LogLevel string
	// Runtimes defines the candidates for the low-level runtime
	Runtimes []string
	// OutputPaths defines the places where logs are written. Can be specified as "stdout", "stderr", or a file path (absolute or relative)
	OutputPaths []string
}

// GetDefaultConfig defines the default values for the config
func GetDefaultConfig() Config {
	c := Config{
		AutoInstrument: true,
		LogLevel:       "debug",
		OutputPaths:    []string{"stderr", "/tmp/dd-shim.log"},
		Runtimes: []string{
			dockerRuncExecutableName,
			runcExecutableName,
		},
	}

	return c
}

func GetConfig() Config {
	cfg := GetDefaultConfig()
	for _, v := range []configOpt{autoInstrument, runtimes, logLevel, outputPaths} {
		v(&cfg)
	}
	return cfg
}

func outputPaths(cfg *Config) {
	if flag, ok := os.LookupEnv(OutputPaths); ok {
		cfg.OutputPaths = strings.Split(flag, ",")
	}
}

func logLevel(cfg *Config) {
	if flag, ok := os.LookupEnv(LogLevel); ok {
		cfg.LogLevel = flag
	}
}

func runtimes(cfg *Config) {
	if flag, ok := os.LookupEnv(Runtimes); ok {
		cfg.Runtimes = strings.Split(flag, ",")
	}
}

var (
	FalseFlags = map[string]bool{
		"n":     true,
		"false": true,
		"0":     true,
	}
)

const (
	AutoInstrument = "DD_AUTO_INSTRUMENT"
	OutputPaths    = "DD_OUTPUT_PATHS"
	LogLevel       = "DD_LOG_LEVEL"
	Runtimes       = "DD_RUNTIMES"
)

func autoInstrument(cfg *Config) {
	if flag, ok := os.LookupEnv(AutoInstrument); ok {
		cfg.AutoInstrument = !FalseFlags[strings.ToLower(flag)]
	}
}
