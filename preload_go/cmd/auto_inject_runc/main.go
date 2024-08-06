package main

import (
	"errors"
	"fmt"
	"github.com/datadog/preload_go"
	"os"
	"strings"

	"github.com/opencontainers/runtime-spec/specs-go"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/datadog/preload_go/docker"
)

const debug = "DD_APM_INSTRUMENTATION_DEBUG"

func main() {
	var err error
	exitCode := 0
	defer os.Exit(exitCode) // runs last
	printVersion := hasVersionFlag(os.Args)
	if printVersion {
		fmt.Printf("%v version %v\n", "Datadog Container Runtime", fmt.Sprintf("v0.0.1\nspec: %v\n", specs.Version))
		return
	}

	cfg := preload_go.GetConfig("/etc/datadog-agent/inject/host_config.yaml")
	// TODO: runc shim doesn't have access to environment, just on Mac?
	if val, ok := os.LookupEnv(debug); ok {
		if !preload_go.FalseFlags[val] {
			cfg.LogLevel = "debug"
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
	logger.Debug("starting runc wrapper")
	defer logger.Debug("exiting runc wrapper")

	id := os.Args[len(os.Args)-1]

	cpf := docker.ContainerInfoFinder{
		Logger:          logger,
		ContainerID:     id,
		Host:            cfg.DockerHost,
		Env:             cfg.Env,
		ContainerLoader: docker.DockerLoadContainer,
	}
	p := docker.Processor{
		Logger:   logger,
		Args:     os.Args,
		Runtimes: cfg.DockerRuntimes,
		Configurator: docker.DefaultConfigurator{
			Cfg:               cfg,
			Logger:            logger,
			ConfigPropsFinder: cpf,
		},
	}
	if err := p.Run(); err != nil {
		if e := (preload_go.IgnoreError{}); errors.As(err, &e) {
			logger.Debug("skipping", zap.Error(err))
		} else {
			logger.Error("error", zap.Error(err))
		}
	}
}

// TODO: this function is a copy of the one in cmd/process -- merge them somewhere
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
