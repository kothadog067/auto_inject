package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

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

//go:generate go run ../deny_builder

func main() {
	var (
		exitCode int
		logger   *zap.Logger
	)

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
		parentCmd, err := getParentCmd()
		if err != nil {
			logger.Error("Failed to get parent cmd", zap.Error(err))
			exitCode = 1
			return
		}
		parentArgs, err := getParentArgs()
		if err != nil {
			logger.Error("Failed to get parent args", zap.Error(err))
			exitCode = 1
			return
		}
		parentArgs = append([]string{parentCmd}, parentArgs...)
		parentEnvs, err := getParentEnvs()
		if err != nil {
			logger.Error("Failed to get parent envs", zap.Error(err))
			exitCode = 1
			return
		}

		err = preload_go.InjectCmd(parentArgs, parentEnvs, cfg, logger)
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

// parseZeroSeparatedBytes parses the format of how argv and envp are stored in /proc
// The format is <arg0>\0 <arg1>\0
func parseZeroSeparatedBytes(b []byte) []string {
	// Remove trailling null byte
	if len(b) > 0 && b[len(b)-1] == 0 {
		b = b[0 : len(b)-1]
	}
	strs := []string{}
	for _, arg := range bytes.Split(b, []byte{0}) {
		strs = append(strs, string(arg))
	}
	return strs
}

func getParentCmd() (string, error) {
	ppid := os.Getppid()
	return os.Readlink(fmt.Sprintf("/proc/%v/exe", ppid))
}

func getParentArgs() ([]string, error) {
	ppid := os.Getppid()
	parentArgFile, err := os.Open(fmt.Sprintf("/proc/%v/cmdline", ppid))
	if err != nil {
		return nil, err
	}
	defer parentArgFile.Close()
	rawArgs, err := io.ReadAll(parentArgFile)
	if err != nil {
		return nil, err
	}
	return parseZeroSeparatedBytes(rawArgs), nil
}

func getParentEnvs() ([]string, error) {
	ppid := os.Getppid()
	parentEnvFile, err := os.Open(fmt.Sprintf("/proc/%v/environ", ppid))
	if err != nil {
		return nil, err
	}
	defer parentEnvFile.Close()
	rawEnvs, err := io.ReadAll(parentEnvFile)
	if err != nil {
		return nil, err
	}
	return parseZeroSeparatedBytes(rawEnvs), nil
}
