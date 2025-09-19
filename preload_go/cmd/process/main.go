//go:build linux

package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/datadog/preload_go/config"

	"go.uber.org/zap"

	"github.com/datadog/preload_go"
	"github.com/datadog/preload_go/common"
	"github.com/datadog/preload_go/configurablepolicies"
	"github.com/datadog/preload_go/forwarder"
	"github.com/datadog/preload_go/telemetry"
	"github.com/datadog/preload_go/version"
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
	cmdExitCodeTimeoutOutputWritten    = 52 // Output was written, injection can continue
	cmdExitCodeTimeoutOutputNotWritten = 53 // Output was not written, injection should stop

	cmdExitCodeInvalidArgs    = 54
	cmdExitCodeInjectionError = 55
)

type SubCommand string

const (
	Inject            SubCommand = "inject"
	LibraryEntrypoint SubCommand = "library_entrypoint"
	ApplyConfig       SubCommand = "apply-config"
	CrashReceiver     SubCommand = "crash_receiver"
	Version           SubCommand = "version"
)

//go:generate go run ../deny_builder

func main() {
	var (
		exitCode int
		logger   *zap.Logger
	)
	defer func() { os.Exit(exitCode) }() // runs last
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

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "should have at least 1 arg (subcommand); exiting")
		exitCode = 1
		return
	}
	cmd := SubCommand(os.Args[1])

	outputWritten := &atomic.Bool{}
	switch cmd {
	case Inject, LibraryEntrypoint, CrashReceiver:
		setupExitTimeout(outputWritten, processMaxRunTime)
	}

	cfg := config.GetConfig("/etc/datadog-agent/inject/host_config.yaml")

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

	defer func() {
		_ = logger.Sync() // flushes buffer, if any
	}()
	logger.Debug("starting process")
	defer logger.Debug("exiting process")

	switch cmd {
	case Inject:
		var language, version, runtimeID string

		switch len(os.Args) {
		case 4:
			language = os.Args[3]
		case 5:
			language = os.Args[3]
			version = os.Args[4]
		case 6:
			language = os.Args[3]
			version = os.Args[4]
			runtimeID = os.Args[5]
		default:
			logger.Error("inject should have at least libc_version and language; exiting")
			os.Exit(cmdExitCodeInvalidArgs)
		}
		libcVersion := os.Args[2]

		err = preload_go.InjectFromParentProcess(cfg, logger, outputWritten, libcVersion, language, version, runtimeID)
		if err != nil {
			logger.Error("error injecting", zap.Error(err))
			exitCode = cmdExitCodeInjectionError
		}
	case LibraryEntrypoint:
		// If the executable name is library_entrypoint_forwarder then our job is to forward the given telemetry encoded in
		// json and passed via arg[2] or stdin.
		tc := telemetry.NewDefaultClient(logger)
		err = forwarder.HandleEntryPointTelemetry(logger, tc, os.Args, bufio.NewReader(os.Stdin))
		if err != nil {
			logger.Error("error handling entrypoint telemetry", zap.Error(err))
			exitCode = 1
		}
	case ApplyConfig:
		err = configurablepolicies.CompilePolicies()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error validating and applying the injection configuration: %v", err)
			exitCode = 1
		}
	case CrashReceiver:
		tc := telemetry.NewDefaultClient(logger)
		var crashTags []string
		if len(os.Args) > 2 {
			signalNum, _ := strconv.Atoi(os.Args[2])
			sigName := "unknown"
			switch signalNum {
			case int(syscall.SIGSEGV):
				sigName = "SIGSEGV"
			case int(syscall.SIGABRT):
				sigName = "SIGABRT"
			case int(syscall.SIGBUS):
				sigName = "SIGBUS"
			}
			crashTags = append(crashTags, "signal:"+sigName)
		}
		tc.Incr(telemetry.Meta{}, telemetry.Inc("inject.crash", crashTags...))

		err = tc.Flush(context.Background())
		if err != nil {
			logger.Error("failed to send crash telemetry", zap.Error(err))
			exitCode = 1
		} else {
			logger.Info("crash telemetry sent successfully")
		}
	case Version:
		fmt.Printf("Injector version %s\n", version.InjectorVersion)
	default:
		logger.Error("unknown subcommand", zap.String("cmd", string(cmd)))
	}
}

func setupExitTimeout(outputWritten *atomic.Bool, timeout time.Duration) {
	go func() {
		// Inconditionnaly exit after running in order to not block new processes from spawning
		time.Sleep(timeout)
		if outputWritten.Load() {
			os.Exit(cmdExitCodeTimeoutOutputWritten)
		} else {
			os.Exit(cmdExitCodeTimeoutOutputNotWritten)
		}
	}()
}
