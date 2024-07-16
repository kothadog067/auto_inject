package main

import (
	"errors"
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
	defer logger.Debug("exiting runc wrapper")

	id := os.Args[len(os.Args)-1]

	cr := buildConfigReader(logger, cfg)

	cle := preload_go.NewCommandLineEvaluator(preload_go.InjectConfig{
		Logger:               logger,
		TelemetryURL:         "http://localhost/telemetry/proxy/api/v2/apmtelemetry",
		ImmediateTelemetry:   false,
		Platform:             telemetry.Docker,
		IgnoredArguments:     preload_go.IgnoredArguments{},
		InstallerPackagePath: preload_go.DatadogInstallerBase,
		DebRpmPackagePath:    preload_go.DebRPMLibraryPath,
	})

	cpf := docker.ConfigPropsFinder{
		Logger:            logger,
		ContainerID:       id,
		Host:              cfg.Host,
		Env:               cfg.Env,
		GenerateDDService: cfg.GenerateDDService,
		ContainerLoader:   docker.DockerLoadContainer,
	}
	p := docker.Processor{
		Logger:   logger,
		Args:     os.Args,
		Runtimes: cfg.Runtimes,
		Configurator: docker.DefaultConfigurator{
			Cfg:               cfg,
			ConfigReader:      cr,
			Logger:            logger,
			CLE:               cle,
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

func buildConfigReader(logger *zap.Logger, cfg docker.Config) preload_go.ConfigReader {
	var cr preload_go.ConfigReader
	if cfg.ConfigSources == "" {
		logger.Debug("no config specified; using default config")
		cr = preload_go.DefaultConfigReader{}
	} else {
		cr = preload_go.BuildConfigReader(logger, cfg.ConfigSources)
	}
	if cfg.ImageConfigs != nil {
		cr = docker.MultiImageConfigReader{
			ImageConfigs: cfg.ImageConfigs,
			Default:      cr,
		}
	}
	return cr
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
