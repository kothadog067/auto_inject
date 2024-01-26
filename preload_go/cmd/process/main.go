package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/datadog/preload_go/security"

	"github.com/datadog/preload_go/telemetry"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/datadog/preload_go"
)

const (
	// configSources is the env var that specifies where the config should be loaded from.
	//
	// The valid values are:
	//
	//   - REMOTE - load from remote config (not implemented yet)
	//   - BLOB:URL - load from a blob store located at URL
	//   - LOCAL:PATH - load from a local file located at PATH
	//   - BASIC - (default) use hard-coded default values
	//   - OFF -  do nothing
	//
	// Values can be separated by semicolons to indicate multiple possible locations. The first one that
	// returns without an error will be used. Configuration is never merged across configuration sources.
	//
	// If the environment variable is _not_ supplied, the values in /etc/datadog-agent/inject/host_config.yaml
	// are used.
	//
	// If /etc/datadog-agent/inject/host_config.yaml is not present, BASIC configuration is applied.
	configSources = "DD_CONFIG_SOURCES"
	debug         = "DD_APM_INSTRUMENTATION_DEBUG"
	outputPaths   = "DD_APM_INSTRUMENTATION_OUTPUT_PATHS"
)

//go:generate go run ../deny_builder

func main() {
	exitCode := 0           // default state
	defer os.Exit(exitCode) // runs last
	ctx := context.Background()
	inEnvp := os.Environ()

	cfg := getConfig("/etc/datadog-agent/inject/host_config.yaml")

	// if the debug or output paths environment variables are set (most likely
	// because we are running inside a docker container), override what's in the config.
	if val, ok := os.LookupEnv(debug); ok {
		if !preload_go.FalseFlags[val] {
			cfg.LogLevel = "debug"
		}
	}
	if val, ok := os.LookupEnv(outputPaths); ok {
		cfg.OutputPaths = []string{val}
	}

	logger, err := configureLogger(cfg)

	if err != nil {
		// logger isn't set up yet, just kill the process
		fmt.Fprintf(os.Stderr, "invalid logger config; exiting: %+v", err)
		exitCode = 1
		return
	}

	defer logger.Sync() // flushes buffer, if any
	logger.Debug("starting process")
	defer logger.Debug("exiting process")

	if len(os.Args) < 2 {
		logger.Error("should have at least 2 args (guid, filename); exiting")
		exitCode = 1
		return
	}
	guid := os.Args[0]
	inFilename := os.Args[1]
	inArgs := os.Args[2:]

	// TODO: read from same yaml file above.
	// TODO: for backwards compatibility, if the entry is not present, default to true
	//       the agent installer must set tracing_enabled to false when installing by default
	//       installing with DD_INSTRUMENTATION_ENABLED=true will set tracing_enabled to true
	cfg.EnableConfig = getConfigRC("/opt/datadog/inject/inject_config.json")
	// tracing has been disabled on this host, nothing more to do
	if !cfg.EnableConfig.TracingEnabled {
		// TODO: still emit telemetry?
		logger.Debug("tracing disabled; exiting")
		// write output file and exit
		err := writeFile(guid, inFilename, inArgs, inEnvp)
		if err != nil {
			logger.Error("error when writing file", zap.Error(err))
			exitCode = 1
			return
		}
		return
	}

	logger.Debug("arguments", zap.String("inFilename", inFilename), zap.Strings("envs", security.FilterEnvs(inEnvp)))

	// check to see if the inFilename is on the deny list
	if preload_go.Deny(inFilename, inArgs) {
		logger.Debug("not injecting; on deny list")
		// write output file and exit
		err := writeFile(guid, inFilename, inArgs, inEnvp)
		if err != nil {
			logger.Error("error when writing file", zap.Error(err))
			exitCode = 1
			return
		}
		return
	}

	cr := buildConfigReader(logger, cfg, os.Getenv(configSources))
	if cr == nil {
		logger.Debug("not injecting; configuration set to off")
		// write output file and exit
		err := writeFile(guid, inFilename, inArgs, inEnvp)
		if err != nil {
			logger.Error("error when writing file", zap.Error(err))
			exitCode = 1
			return
		}
		return
	}

	platform := telemetry.Direct
	// check to see if the environment variable DD_INJECT_SENDER_TYPE is set. If so, use its value
	if val, ok := os.LookupEnv("DD_INJECT_SENDER_TYPE"); ok {
		platform = telemetry.Platform(val)
	}
	cle := preload_go.NewCommandLineEvaluator(logger, "http://localhost/telemetry/proxy/api/v2/apmtelemetry", platform)
	p := preload_go.Processor{
		Logger:       logger,
		ConfigReader: cr,
		CLE:          cle,
		ConfigPropsFinder: preload_go.USMConfigPropsFinder{
			Logger: logger,
			Env:    cfg.Env,
		},
	}
	updates, err := p.Parser(ctx, preload_go.ProcessInfo{FileName: inFilename, Args: inArgs, Envs: inEnvp})
	if err != nil {
		logger.Error("error when parsing", zap.Error(err))
		// write output file and exit
		err = writeFile(guid, inFilename, inArgs, inEnvp)
		if err != nil {
			logger.Error("error when writing file", zap.Error(err))
		}
		exitCode = 1
		return
	}
	logger.Debug("results", zap.String("outFilename", updates.FileName), zap.Strings("args", updates.Args), zap.Strings("envs", security.FilterEnvs(updates.Envs)))

	for _, v := range cfg.EnableConfig.ServiceEnvConfigs {
		if v.Service == updates.Service && v.Env == updates.Env && !v.TracingEnabled {
			logger.Debug("tracing disabled for this service/env; exiting")
			// write output file and exit
			err := writeFile(guid, inFilename, inArgs, inEnvp)
			if err != nil {
				logger.Error("error when writing file", zap.Error(err))
				exitCode = 1
				return
			}
			return
		}
	}

	// write output file
	err = writeFile(guid, updates.FileName, updates.Args, updates.Envs)
	if err != nil {
		logger.Error("error when writing file", zap.Error(err))
		exitCode = 1
	}
}

type ServiceEnvConfig struct {
	Service        string `json:"service"`
	Env            string `json:"env"`
	TracingEnabled bool   `json:"tracing_enabled"`
}

type TracingEnabledConfig struct {
	TracingEnabled    bool               `json:"tracing_enabled"`
	ServiceEnvConfigs []ServiceEnvConfig `json:"service_env_configs"`
}

func getConfigRC(path string) TracingEnabledConfig {
	// get the config from the remote config service via a file the agent writes
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error finding autoinject config: %v\n", err)
	}
	var cfg TracingEnabledConfig
	err = json.NewDecoder(f).Decode(&cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading autoinject config: %v\n", err)
	}
	return cfg
}

func buildConfigReader(logger *zap.Logger, cfg Config, configSources string) preload_go.ConfigReader {
	var cr preload_go.ConfigReader
	// if the configSources environment variable was set, use that
	// if not, use what we have in the config file
	if configSources != "" {
		return preload_go.BuildConfigReader(logger, configSources)
	}
	if cfg.ConfigSources != "" {
		cr = preload_go.BuildConfigReader(logger, cfg.ConfigSources)
	} else {
		logger.Debug("no config override provided; using default config")
		cr = preload_go.DefaultConfigReader{}
	}

	if cfg.ServiceConfigs != nil {
		cr = preload_go.MultiServiceConfigReader{
			ServiceConfigs: cfg.ServiceConfigs,
			Default:        cr,
		}
	}
	return cr
}

type Config struct {
	LogLevel       string                   `yaml:"log_level"`
	OutputPaths    []string                 `yaml:"output_paths"`
	Env            string                   `yaml:"env"`
	ConfigSources  string                   `yaml:"config_sources"`
	ServiceConfigs []preload_go.NamedConfig `yaml:"service_configs"`
	EnableConfig   TracingEnabledConfig     `yaml:"enable_config"`
}

var positive = map[string]bool{
	"TRUE": true,
	"true": true,
	"1":    true,
	"Y":    true,
	"y":    true,
}

func getDefaultConfig() Config {
	return Config{
		LogLevel:      "off",
		OutputPaths:   []string{"stderr"},
		ConfigSources: "BASIC",
		Env:           "",
	}
}

func getConfig(path string) Config {
	cfg := getDefaultConfig()
	// load from config file located in /etc/datadog-agent/inject/host_config.yaml
	f, err := os.Open(path)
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
	return cfg
}

func configureLogger(cfg Config) (*zap.Logger, error) {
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

func writeFile(guid string, outFilename string, outArgs []string, outEnvp []string) error {
	file, err := os.Create("/tmp/dd_process_info_" + guid)
	if err != nil {
		return err
	}
	defer file.Close()
	w := bufio.NewWriter(file)
	w.WriteString(outFilename)
	w.WriteString("\n\a\n")
	w.WriteString(strconv.Itoa(len(outArgs)))
	w.WriteString("\n\a\n")
	for _, v := range outArgs {
		w.WriteString(v)
		w.WriteString("\n\a\n")
	}
	w.WriteString(strconv.Itoa(len(outEnvp)))
	w.WriteString("\n\a\n")
	for _, v := range outEnvp {
		w.WriteString(v)
		w.WriteString("\n\a\n")
	}
	w.Flush()
	return nil
}
