package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/datadog/preload_go/telemetry"

	"github.com/opencontainers/runtime-spec/specs-go"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/datadog/preload_go"
	"github.com/datadog/preload_go/docker"
)

func main() {
	exitCode := 0
	defer os.Exit(exitCode) // runs last
	printVersion := hasVersionFlag(os.Args)
	if printVersion {
		fmt.Printf("%v version %v\n", "Datadog Container Runtime", fmt.Sprintf("v0.0.1\nspec: %v\n", specs.Version))
		return
	}

	cfg := docker.GetConfig("/etc/datadog-agent/inject/docker_config.yaml")

	logger, err := configureLogger(cfg)
	if err != nil {
		// logger isn't set up yet, just kill the process
		fmt.Fprintf(os.Stderr, "invalid logger config; exiting: %+v", err)
		exitCode = 1
		return
	}

	defer logger.Sync() // flushes buffer, if any
	logger.Debug("starting runc wrapper")
	logger.Debug("arguments", zap.Strings("args", os.Args))
	defer logger.Debug("exiting runc wrapper")

	id := os.Args[len(os.Args)-1]
	cr := preload_go.BuildConfigReader(logger, cfg.ConfigSources)
	cle := preload_go.NewCommandLineEvaluator(logger, "http://localhost/telemetry/proxy/api/v2/apmtelemetry", telemetry.Docker)
	p := docker.Processor{
		Logger:     logger,
		Args:       os.Args,
		Runtimes:   cfg.Runtimes,
		AutoInject: cfg.AutoInject,
		Configurator: docker.DefaultConfigurator{
			Cfg:    cfg,
			CR:     cr,
			Logger: logger,
			CLE:    cle,
			ConfigPropsFinder: docker.ConfigPropsFinder{
				Logger:          logger,
				ContainerID:     id,
				Env:             cfg.Env,
				ContainerLoader: docker.DockerLoadContainer,
			},
		},
	}

	if cr == nil {
		logger.Debug("no valid config; exiting")
		err := p.Skip()
		if err != nil {
			logger.Debug("error starting real runtime", zap.Error(err))
			exitCode = 1
			return
		}
		return
	}

	if err := p.Run(); err != nil {
		logger.Error("error", zap.Error(err))
	}
}

func configureLogger(cfg docker.Config) (*zap.Logger, error) {
	logCfg := zap.NewProductionConfig()
	if realLevel, err := zapcore.ParseLevel(cfg.LogLevel); err != nil {
		// logger isn't set up yet
		fmt.Fprintf(os.Stderr, "invalid log level in config: %s; ignoring: %+v", cfg.LogLevel, err)
	} else {
		logCfg.Level = zap.NewAtomicLevelAt(realLevel)
	}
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
