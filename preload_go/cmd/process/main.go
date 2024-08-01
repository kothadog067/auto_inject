package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/datadog/preload_go"
)

const (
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
	cfg := preload_go.GetConfig("/etc/datadog-agent/inject/host_config.yaml")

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

	// load the legacy library configuration, if used
	cfg.LibraryConfig = preload_go.GetLegacyLibraryConfig(logger)

	if len(os.Args) < 2 {
		logger.Error("should have at least 1 arg (subcommand); exiting")
		exitCode = 1
		return
	}

	ctx := context.Background()

	// the host injector can be invoked within a docker container if a subprocess is instrumented, in which case
	// the sender type env var is set to "docker"
	containerEnv := preload_go.ContainerEnvNone
	if val, ok := os.LookupEnv("DD_INJECT_SENDER_TYPE"); ok {
		switch val {
		case "docker":
			containerEnv = preload_go.ContainerEnvDocker
		case "k8s":
			containerEnv = preload_go.ContainerEnvK8s
		}
	}

	tc := preload_go.NewTelemetryClient(
		logger,
		[]string{
			fmt.Sprintf("injector_version:%s", preload_go.InjectorVersion),
			fmt.Sprintf("container_env:%s", containerEnv),
		},
	)
	defer func() {
		if err := tc.Flush(ctx); err != nil {
			logger.Error("error sending telemetry", zap.Error(err))
		}
	}()

	cmd := os.Args[1]
	switch cmd {
	case "inject":
		err := preload_go.InjectCmd(logger, tc, os.Args[2:], os.Environ(), cfg)
		if err != nil {
			logger.Error("error injecting", zap.Error(err))
			exitCode = 1
		}
	default:
		logger.Error("unknown subcommand", zap.String("cmd", cmd))
	}
}

func configureLogger(cfg preload_go.InjectionConfig) (*zap.Logger, error) {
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
