package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/datadog/preload_go"
)

//go:generate go run ../deny_builder

func main() {
	exitCode := 0           // default state
	defer os.Exit(exitCode) // runs last
	cfg := preload_go.ResolveInjectorConfig("/etc/datadog-agent/inject/host_config.yaml")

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
		err := preload_go.InjectCmd(os.Args[2:], os.Environ(), cfg, tc, logger)
		if err != nil {
			logger.Error("error injecting", zap.Error(err))
			exitCode = 1
		}
	default:
		logger.Error("unknown subcommand", zap.String("cmd", cmd))
	}
}

func configureLogger(cfg preload_go.InjectorConfig) (*zap.Logger, error) {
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
