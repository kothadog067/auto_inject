package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/vmihailenco/msgpack/v5"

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
	// ignoredProcesses: to set a list of processes(seperated by comma) to be ignored from instrumentation.
	//					 We can use file path simple regex https://pkg.go.dev/path/filepath@go1.21.6#Match
	//					 We support double star (**) matches in golang's path.Match. See https://github.com/bmatcuk/doublestar
	// Use <lag>IgnoredArgs to set a list of arguments(seperated by comma). If a <lang> command contains one of these args the process will be ignored from instrumentation.
	configSources     = "DD_CONFIG_SOURCES"
	debug             = "DD_APM_INSTRUMENTATION_DEBUG"
	outputPaths       = "DD_APM_INSTRUMENTATION_OUTPUT_PATHS"
	ignoredProcesses  = "DD_IGNORED_PROCESSES"
	javaIgnoredArgs   = "DD_JAVA_IGNORED_ARGS"
	dotnetIgnoredArgs = "DD_DOTNET_IGNORED_ARGS"
	nodeIgnoredArgs   = "DD_NODE_IGNORED_ARGS"
	rubyIgnoredArgs   = "DD_RUBY_IGNORED_ARGS"
	pythonIgnoredArgs = "DD_PYTHON_IGNORED_ARGS"
	generateDDService = "DD_GENERATE_DD_SERVICE"
)

//go:generate go run ../deny_builder

func main() {
	exitCode := 0           // default state
	defer os.Exit(exitCode) // runs last
	ctx := context.Background()
	inEnvp := os.Environ()

	cfg := getConfig("/etc/datadog-agent/inject/host_config.yaml")

	processOutputWriter := os.Stdout

	// if the debug, output paths or ignored processes environment variables are set (most likely
	// because we are running inside a docker container), override what's in the config.
	if val, ok := os.LookupEnv(debug); ok {
		if !preload_go.FalseFlags[val] {
			cfg.LogLevel = "debug"
		}
	}
	if val, ok := os.LookupEnv(outputPaths); ok {
		cfg.OutputPaths = []string{val}
	}
	if val, ok := os.LookupEnv(ignoredProcesses); ok {
		cfg.IgnoredProcesses = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(javaIgnoredArgs); ok {
		cfg.IgnoredArguments.Java = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(dotnetIgnoredArgs); ok {
		cfg.IgnoredArguments.DotNet = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(nodeIgnoredArgs); ok {
		cfg.IgnoredArguments.Node = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(rubyIgnoredArgs); ok {
		cfg.IgnoredArguments.Ruby = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(pythonIgnoredArgs); ok {
		cfg.IgnoredArguments.Python = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(generateDDService); ok {
		if generate, err := strconv.ParseBool(val); err == nil {
			cfg.GenerateDDService = generate
		}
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
		logger.Error("should have at least 1 arg (subcommand); exiting")
		exitCode = 1
		return
	} else if os.Args[1] == "library_entrypoint" {
		// If the executable name is library_entrypoint_forwarder then our job is to forward the given telemetry encoded in
		// json and passed via arg[2] or stdin.
		tc := NewTelemetryClient(
			logger,
			telemetry.ClientConfig{
				URL:                  "http://localhost/telemetry/proxy/api/v2/apmtelemetry",
				UnixDomainSocketPath: preload_go.UnixDomainSocketPath,
			},
			"datadog.apm.inject.library_entrypoint",
		)
		err = HandleEntryPointTelemetry(logger, tc, os.Args, bufio.NewReader(os.Stdin))
		if err != nil {
			logger.Error("error handling entrypoint telemetry", zap.Error(err))
			exitCode = 1
		}
		return
	} else if os.Args[1] == "inject" {
		inFilename := os.Args[1]
		inArgs := os.Args[2:]

		logger.Debug("arguments", zap.String("inFilename", inFilename), zap.Strings("envs", security.FilterEnvs(inEnvp)))

		// check to see if the inFilename is on the deny list
		if preload_go.Deny(inFilename, inArgs) {
			logger.Debug("not injecting; on deny list")
			// write output file and exit
			err := writeProcessOutput(processOutputWriter, inFilename, inArgs, inEnvp)
			if err != nil {
				logger.Error("error when writing file", zap.Error(err))
				exitCode = 1
				return
			}
			return
		}
		// check to see if the inFilename and args comply with the user deny list patterns
		if preload_go.UserIgnoredProcesses(logger, inFilename, cfg.IgnoredProcesses) {
			logger.Debug("not injecting; on user deny list")
			// write output file and exit
			err := writeProcessOutput(processOutputWriter, inFilename, inArgs, inEnvp)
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
			err := writeProcessOutput(processOutputWriter, inFilename, inArgs, inEnvp)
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
		cle := preload_go.NewCommandLineEvaluator(logger, "http://localhost/telemetry/proxy/api/v2/apmtelemetry", platform, cfg.IgnoredArguments)
		p := preload_go.Processor{
			Logger:       logger,
			ConfigReader: cr,
			CLE:          cle,
			ConfigPropsFinder: preload_go.USMConfigPropsFinder{
				Logger:            logger,
				Env:               cfg.Env,
				GenerateDDService: cfg.GenerateDDService,
			},
		}
		updates, err := p.Parser(ctx, preload_go.ProcessInfo{FileName: inFilename, Args: inArgs, Envs: inEnvp})
		if err != nil {
			if e := (preload_go.IgnoreError{}); errors.As(err, &e) {
				logger.Debug("skipping", zap.Error(err))
			} else {
				logger.Error("error when parsing", zap.Error(err))
			}
			// write output file and exit
			err = writeProcessOutput(processOutputWriter, inFilename, inArgs, inEnvp)
			if err != nil {
				logger.Error("error when writing file", zap.Error(err))
			}
			exitCode = 1
			return
		}
		logger.Debug("results", zap.String("outFilename", updates.FileName), zap.Strings("envs", security.FilterEnvs(updates.Envs)))

		// write output file
		err = writeProcessOutput(processOutputWriter, updates.FileName, updates.Args, updates.Envs)
		if err != nil {
			logger.Error("error when writing file", zap.Error(err))
			exitCode = 1
		}
	} else {
		logger.Error("invalid subcommand; exiting", zap.String("subcommand", os.Args[1]))
		exitCode = 1
	}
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
	LogLevel          string                      `yaml:"log_level"`
	OutputPaths       []string                    `yaml:"output_paths"`
	Env               string                      `yaml:"env"`
	ConfigSources     string                      `yaml:"config_sources"`
	ServiceConfigs    []preload_go.NamedConfig    `yaml:"service_configs"`
	IgnoredProcesses  []string                    `yaml:"ignored_processes"`
	IgnoredArguments  preload_go.IgnoredArguments `yaml:"ignored_arguments"`
	GenerateDDService bool                        `yaml:"generate_dd_service"`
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
		LogLevel:          "off",
		OutputPaths:       []string{"stderr"},
		ConfigSources:     "BASIC",
		Env:               "",
		GenerateDDService: true,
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

type ProcessOutput struct {
	FileName []byte   `msgpack:"fileName"`
	Args     [][]byte `msgpack:"args"`
	Envs     [][]byte `msgpack:"envs"`
}

func writeProcessOutput(w io.Writer, outFilename string, outArgs []string, outEnvp []string) error {

	output, err := msgpack.Marshal(ProcessOutput{
		FileName: []byte(outFilename),
		Args:     stringSliceToBytesSlice(outArgs),
		Envs:     stringSliceToBytesSlice(outEnvp),
	})
	if err != nil {
		return err
	}
	_, err = w.Write(output)
	if err != nil {
		return err
	}
	return nil
}

func stringSliceToBytesSlice(sl []string) [][]byte {
	bl := make([][]byte, len(sl))
	for i, s := range sl {
		bl[i] = []byte(s)
	}
	return bl
}
