package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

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

const processMaxRunTime = time.Second * 1
// Arbitrary return code used to signal that this command timed out.
// return codes on linux should be between 1 and 127, and both extremities
// of the range are taken.  
const cmdTimeoutExitCode = 52

//go:generate go run ../deny_builder

func main() {
	var (
		exitCode int
		logger   *zap.Logger
	)

	go func() {
		// Inconditionnaly exit after running in order to not block new processes from spawning
		time.Sleep(processMaxRunTime)
		os.Exit(cmdTimeoutExitCode)
	}()

	defer os.Exit(exitCode) // runs last
	defer func() {
		if err := recover(); err != nil {
			exitCode = 1
			if logger != nil {
				logger.Debug("panic", zap.Any("err", err))
			} else {
				fmt.Fprintf(os.Stderr, "panic: %+v", err)
			}
		}
	}()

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

	logger, err := preload_go.ConfigureLogger(cfg)
	if err != nil {
		// logger isn't set up yet, just kill the process
		fmt.Fprintf(os.Stderr, "invalid logger config; exiting: %+v", err)
		exitCode = 1
		return
	}

	defer func() {
		_ = logger.Sync() // flushes buffer, if any
	}()
	logger.Debug("starting process")
	defer logger.Debug("exiting process")

	// load the legacy library configuration, if used
	cfg.LibraryConfig = preload_go.GetLegacyLibraryConfig(logger)

	if len(os.Args) < 2 {
		logger.Error("should have at least 1 arg (subcommand); exiting")
		exitCode = 1
		return
	}
	cmd := os.Args[1]
	switch cmd {
	case "inject":
		parentCmd, err := preload_go.GetParentCmd()
		if err != nil {
			logger.Error("Failed to get parent cmd", zap.Error(err))
			exitCode = 1
			return
		}
		parentArgs, err := preload_go.GetParentArgs()
		if err != nil {
			logger.Error("Failed to get parent args", zap.Error(err))
			exitCode = 1
			return
		}
		parentArgs = append([]string{parentCmd}, parentArgs...)
		parentEnvs, err := preload_go.GetParentEnvs()
		if err != nil {
			logger.Error("Failed to get parent envs", zap.Error(err))
			exitCode = 1
			return
		}
		libc, err := preload_go.GetLibcVersion()
		if err != nil {
			logger.Error("Failed to get libc version", zap.Error(err))
			exitCode = 1
			return
		}

		err = preload_go.InjectCmd(parentArgs, parentEnvs, libc, cfg, logger)
		if err != nil {
			logger.Error("error injecting", zap.Error(err))
			exitCode = 1
		}
	case "library_entrypoint":
		// If the executable name is library_entrypoint_forwarder then our job is to forward the given telemetry encoded in
		// json and passed via arg[2] or stdin.
		tc := preload_go.NewTelemetryClient(logger)
		err = preload_go.HandleEntryPointTelemetry(logger, tc, os.Args, bufio.NewReader(os.Stdin))
		if err != nil {
			logger.Error("error handling entrypoint telemetry", zap.Error(err))
			exitCode = 1
		}
	default:
		logger.Error("unknown subcommand", zap.String("cmd", cmd))
	}
}
