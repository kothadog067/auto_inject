package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/datadog/preload_go/config"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/common"
	"github.com/datadog/preload_go/forwarder"
	"github.com/datadog/preload_go/telemetry"
)

const (
	debug       = "DD_APM_INSTRUMENTATION_DEBUG"
	outputPaths = "DD_APM_INSTRUMENTATION_OUTPUT_PATHS"
)

const processMaxRunTime = time.Second * 1

const (
	// Arbitrary return codes used to signal that this command timed out.
	// return codes on linux should be between 1 and 127, and both extremities
	// of the range are taken.
	cmdExitCodeTimeoutOutputNotWritten = 53 // Output was not written, injection should stop
)

type SubCommand string

const (
	LibraryEntrypoint SubCommand = "library_entrypoint"
)

func main() {
	var (
		exitCode int
		logger   *zap.Logger
	)
	defer func() {
		if logger != nil {
			logger.Debug("exiting process")
			_ = logger.Sync() // flushes buffer, if any
		}
		if err := recover(); err != nil {
			exitCode = 1
			if logger != nil {
				logger.Debug("panic", zap.Any("err", err))
			} else {
				fmt.Fprintf(os.Stderr, "panic: %+v", err)
			}
		}
		os.Exit(exitCode)
	}()

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "should have at least 1 arg (subcommand); exiting")
		exitCode = 1
		return
	}

	go func() {
		// Inconditionnaly exit after running in order to not block new processes from spawning
		time.Sleep(processMaxRunTime)
		os.Exit(cmdExitCodeTimeoutOutputNotWritten)
	}()

	cfg := getConfig()
	// if the debug, output paths or ignored processes environment variables are set (most likely
	// because we are running inside a docker container), override what's in the config.
	if val, ok := os.LookupEnv(debug); ok {
		if !common.FalseFlags[val] {
			cfg.LogLevel = "debug"
		}
	}
	if val, ok := os.LookupEnv(outputPaths); ok {
		cfg.OutputPaths = []string{val}
	}
	logger, err := config.ConfigureLogger(cfg)
	if err != nil {
		// logger isn't set up yet, just kill the process
		fmt.Fprintf(os.Stderr, "invalid logger config; exiting: %+v", err)
		exitCode = 1
		return
	}

	logger.Debug("starting process")

	cmd := SubCommand(os.Args[1])
	switch cmd {
	case LibraryEntrypoint:
		// If the executable name is library_entrypoint_forwarder then our job is to forward the given telemetry encoded in
		// json and passed via arg[2] or stdin.
		tc := telemetry.NewDefaultClient(logger)
		err := forwarder.HandleEntryPointTelemetry(logger, tc, os.Args, bufio.NewReader(os.Stdin))
		if err != nil {
			logger.Error("error handling entrypoint telemetry", zap.Error(err))
			exitCode = 1
		}
	default:
		logger.Error("unknown subcommand", zap.String("cmd", string(cmd)))
	}
}
