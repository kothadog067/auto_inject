package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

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
	senderType        = "DD_INJECT_SENDER_TYPE"
)

//go:generate go run ../deny_builder

func main() {
	exitCode := 0           // default state
	defer os.Exit(exitCode) // runs last

	cfg := getConfig("/etc/datadog-agent/inject/host_config.yaml")
	envOverrideConfig(&cfg)

	logger, err := configureLogger(cfg, os.Args[1])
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
		logger.Debug("should have at least 2 args (binary cmd ...)")
		exitCode = 1
		return
	}

	cmd := os.Args[1]
	switch cmd {
	case "process":
		err := processCmd(cfg, logger)
		if err != nil {
			logger.Debug("fatal error", zap.Error(err))
			exitCode = 1
		}
	case "telemetry":
		err = telemetryCmd(cfg, logger)
		if err != nil {
			logger.Debug("fatal error", zap.Error(err))
			exitCode = 1
		}
	default:
		logger.Debug("unrecognized command", zap.String("command", cmd))
		exitCode = 1
	}

}

func processCmd(cfg Config, logger *zap.Logger) (err error) {
	ctx := context.Background()
	inEnvp := os.Environ()
	telemetryClient := telemetry.NewNoopLocalClient()

	ignoreProcess := true
	defer func() {
		if ignoreProcess {
			if err := telemetryClient.WriteIgnored(); err != nil {
				logger.Debug("writing telemetry ignored", zap.Error(err))
			}
		}
	}()

	processOutputWriter := os.Stdout

	if len(os.Args) < 3 {
		return fmt.Errorf("should have at least 2 args (binary, filename)")
	}
	inFilename := os.Args[2]
	inArgs := os.Args[3:]

	logger.Debug("arguments", zap.String("inFilename", inFilename), zap.Strings("envs", security.FilterEnvs(inEnvp)))

	for _, e := range os.Environ() {
		if rest, found := strings.CutPrefix(e, "_DD_TELEMETRY_INJECTOR_PIPE_FD="); found {
			fd, err := strconv.Atoi(rest)
			if err != nil {
				break
			}
			telemetryClient = telemetry.NewPipeFdLocalClient(fd)
		}
	}

	// check to see if the inFilename is on the deny list
	if preload_go.Deny(inFilename, inArgs) {
		logger.Debug("not injecting; on deny list")
		// write output file and exit
		return writeProcessOutput(processOutputWriter, inFilename, inArgs, inEnvp)
	}
	// check to see if the inFilename and args comply with the user deny list patterns
	if preload_go.UserIgnoredProcesses(logger, inFilename, cfg.IgnoredProcesses) {
		logger.Debug("not injecting; on user deny list")
		// write output file and exit
		return writeProcessOutput(processOutputWriter, inFilename, inArgs, inEnvp)
	}
	cr := buildConfigReader(logger, cfg, os.Getenv(configSources))
	if cr == nil {
		logger.Debug("not injecting; configuration set to off")
		// write output file and exit
		return writeProcessOutput(processOutputWriter, inFilename, inArgs, inEnvp)
	}

	cle := preload_go.NewCommandLineEvaluator(logger, telemetryClient, cfg.Platform, cfg.IgnoredArguments)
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
			ignoreProcess = false
			logger.Error("error when parsing", zap.Error(err))
		}
		// write output file and exit
		return writeProcessOutput(processOutputWriter, inFilename, inArgs, inEnvp)
	}
	ignoreProcess = false
	logger.Debug("results", zap.String("outFilename", updates.FileName), zap.Strings("envs", security.FilterEnvs(updates.Envs)))

	// write output file
	return writeProcessOutput(processOutputWriter, updates.FileName, updates.Args, updates.Envs)
}

func telemetryCmd(cfg Config, logger *zap.Logger) (err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	watcher := telemetry.NewTelemetryWatcher(telemetry.ClientConfig{
		URL:                  telemetry.DefaultURL,
		UnixDomainSocketPath: preload_go.UnixDomainSocketPath,
	}, cfg.Platform, logger)

	watcher.ForwardTelemetry(ctx, time.Second*2)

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
	Platform          telemetry.Platform          `yaml:"-"`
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
		Platform:          telemetry.Direct,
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

func envOverrideConfig(cfg *Config) {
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
	if val, ok := os.LookupEnv(senderType); ok {
		cfg.Platform = telemetry.Platform(val)
	}
}

func configureLogger(cfg Config, command string) (*zap.Logger, error) {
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
	logger, err := logCfg.Build()
	if err != nil {
		return nil, err
	}
	return logger.With(zap.String("command", command)), nil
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
		return fmt.Errorf("error when marshalling process output: %w", err)
	}
	_, err = w.Write(output)
	if err != nil {
		return fmt.Errorf("error when writing process output: %w", err)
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
