package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/datadog/preload_go/security"
	"github.com/datadog/preload_go/telemetry"

	"gopkg.in/yaml.v3"

	"github.com/vmihailenco/msgpack/v5"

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

const telemetryPath = "/telemetry/proxy/api/v2/apmtelemetry"

func main() {
	exitCode := 0           // default state
	defer os.Exit(exitCode) // runs last
	cfg := getConfig("/etc/datadog-agent/inject/host_config.yaml")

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
	}
	cmd := os.Args[1]
	switch cmd {
	case "inject":
		err := injectCmd(os.Args[2:], os.Environ(), cfg, logger)
		if err != nil {
			logger.Error("error injecting", zap.Error(err))
			exitCode = 1
		}
	default:
		logger.Error("unknown subcommand", zap.String("cmd", cmd))
	}
}

func injectCmd(args []string, inEnvp []string, cfg Config, logger *zap.Logger) error {
	ctx := context.Background()
	if len(args) < 2 {
		return fmt.Errorf("invalid number of args, at least 2 args (libc, filename) are required; got %d", len(args))
	}
	libc := preload_go.LibC(args[0])
	inFilename := args[1]
	var inArgs []string
	if len(args) > 2 {
		inArgs = args[2:]
	}
	processOutputWriter := os.Stdout

	logger.Debug("arguments", zap.String("inFilename", inFilename), zap.String("libc", string(libc)), zap.Strings("envs", security.FilterEnvs(inEnvp)))

	// check to see if the inFilename is on the deny list
	if preload_go.Deny(inFilename, inArgs) {
		logger.Debug("not injecting; on deny list")
		// write output file and exit
		err := writeProcessOutput(processOutputWriter, nil)
		if err != nil {
			return fmt.Errorf("error when writing file: %w", err)
		}
		return nil
	}

	// check to see if the inFilename and args comply with the user deny list patterns
	if preload_go.UserIgnoredProcesses(logger, inFilename, cfg.IgnoredProcesses) {
		logger.Debug("not injecting; on user deny list")
		// write output file and exit
		err := writeProcessOutput(processOutputWriter, nil)
		if err != nil {
			return fmt.Errorf("error when writing file: %w", err)
		}
		return nil
	}

	cr := buildConfigReader(logger, cfg, os.Getenv(configSources))
	if cr == nil {
		logger.Debug("not injecting; configuration set to off")
		// write output file and exit
		err := writeProcessOutput(processOutputWriter, nil)
		if err != nil {
			return fmt.Errorf("error when writing file: %w", err)
		}
		return nil
	}

	// check to see if the environment variable DD_INJECT_SENDER_TYPE is set. If so, use its value
	platform := telemetry.Direct
	if val, ok := os.LookupEnv("DD_INJECT_SENDER_TYPE"); ok {
		platform = telemetry.Platform(val)
	}

	telemetryHost := "http://localhost"
	statsdAddr := "unix://" + preload_go.DogstatsDSocketPath
	if platform.IsK8S() {
		if val, ok := os.LookupEnv("DD_TRACE_AGENT_URL"); ok {
			telemetryHost = val
		}
		if val, ok := os.LookupEnv("DD_DOGSTATSD_URL"); ok {
			statsdAddr = val
		}
	}

	cle := preload_go.NewCommandLineEvaluator(preload_go.CommandLineEvaluatorOptions{
		Logger: logger,
		Telemetry: preload_go.TelemetryOptions{
			Platform:  platform,
			URL:       telemetryHost + telemetryPath,
			Immediate: false,
		},
		StatsD:           preload_go.StatsDOptions{Address: statsdAddr},
		IgnoredArguments: cfg.IgnoredArguments,
	})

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
	updates, err := p.Parser(ctx, preload_go.ProcessInfo{Libc: libc, FileName: inFilename, Args: inArgs, Envs: inEnvp})
	defer func() {
		if updates.SendTelemetry != nil {
			updates.SendTelemetry()
		}
	}()
	if err != nil {
		if e := (preload_go.IgnoreError{}); errors.As(err, &e) {
			logger.Debug("skipping", zap.Error(err))
		} else {
			logger.Error("error when parsing", zap.Error(err))
		}
		// write output file and exit
		e := writeProcessOutput(processOutputWriter, nil)
		if e != nil {
			logger.Error("error when writing file", zap.Error(e))
		}
		return fmt.Errorf("error when parsing: %v", err)
	}
	logger.Debug("results", zap.Strings("envs", security.FilterEnvs(preload_go.EnvVarsToString(updates.EnvsToUpdate))))

	// write output file
	err = writeProcessOutput(processOutputWriter, updates.EnvsToUpdate)
	if err != nil {
		return fmt.Errorf("error when writing result: %w", err)
	}
	return nil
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
	Envs []Env `msgpack:"envs"`
}

type Env struct {
	Key   []byte `msgpack:"k"`
	Value []byte `msgpack:"v"`
}

func convertEnvVarsToProcessOutput(envVars []preload_go.EnvVar) ProcessOutput {
	envs := make([]Env, len(envVars))
	for i, ev := range envVars {
		envs[i] = Env{
			Key:   []byte(ev.Key),
			Value: []byte(ev.Value),
		}
	}
	return ProcessOutput{Envs: envs}
}

func writeProcessOutput(w io.Writer, envs []preload_go.EnvVar) error {
	output, err := msgpack.Marshal(convertEnvVarsToProcessOutput(envs))
	if err != nil {
		return err
	}
	_, err = w.Write(output)
	return err
}
