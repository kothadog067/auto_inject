package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/opencontainers/runtime-spec/specs-go"
	"go.uber.org/zap"

	"github.com/datadog/preload_go"
	"github.com/datadog/preload_go/docker"
	"github.com/datadog/preload_go/processor"
)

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

	printVersion := hasVersionFlag(os.Args)
	if printVersion {
		fmt.Printf("%v version %v\n", "Datadog Container Runtime", fmt.Sprintf("v0.0.1\nspec: %v\n", specs.Version))
		return
	}

	cfg := preload_go.GetConfig("/etc/datadog-agent/inject/docker_config.yaml")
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
	logger.Debug("starting runc wrapper")
	defer logger.Debug("exiting runc wrapper")

	cfg.LibraryConfig = preload_go.GetLegacyLibraryConfig(logger)

	p := docker.Processor{
		Logger:   logger,
		Args:     os.Args,
		Runtimes: []string{"docker-runc", "runc"},
		Configurator: docker.DefaultConfigurator{
			Cfg:    cfg,
			Logger: logger,
		},
	}

	if err := p.Run(); err != nil {
		if e := (processor.IgnoreError{}); errors.As(err, &e) {
			logger.Debug("skipping", zap.Error(err))
		} else {
			logger.Error("error", zap.Error(err))
		}
	}
}

func hasVersionFlag(args []string) bool {
	for i := 0; i < len(args); i++ {
		param := args[i]

		parts := strings.SplitN(param, "=", 2)
		trimmed := strings.TrimLeft(parts[0], "-")
		// If this is not a flag we continue
		if parts[0] == trimmed {
			continue
		}

		// Check the version flag
		if trimmed == "version" {
			return true
		}
	}

	return false
}
