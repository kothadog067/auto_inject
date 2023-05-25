package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/datadog/preload_go/security"

	"github.com/datadog/preload_go/telemetry"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/datadog/preload_go"
)

const (
	// configSources is the env var that specifies where the config should be loaded from.
	//
	// The valid values are:
	//
	//   - REMOTE - load from remote config (not implemented yet)
	//   - BLOB:URL - load from a blob store located at URL
	//   - LOCAL:PATH - load from a local file located at PATH
	//   - BASIC - use hard-coded default values
	//   - OFF - (default) do nothing
	//
	// Values can be separated by semicolons to indicate multiple possible locations. The first one that
	// returns without an error will be used. Configuration is never merged across configuration sources.
	configSources = "DD_CONFIG_SOURCES"
	debugFlag     = "DD_INJECT_DEBUG"
	outputPaths   = "DD_OUTPUT_PATHS"
	env           = "DD_ENV"
	service       = "DD_SERVICE"
	version       = "DD_VERSION"
)

//go:generate go run ../deny_builder

func main() {
	exitCode := 0           // default state
	defer os.Exit(exitCode) // runs last
	ctx := context.Background()
	inEnvp := os.Environ()

	cfg := getConfig()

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

	if len(os.Args) < 2 {
		logger.Error("should have at least 2 args (guid, filename); exiting")
		exitCode = 1
		return
	}
	guid := os.Args[0]
	inFilename := os.Args[1]
	inArgs := os.Args[2:]

	logger.Debug("arguments", zap.String("inFilename", inFilename), zap.Strings("envs", security.FilterEnvs(inEnvp)))

	// check to see if the inFilename is on the deny list
	if preload_go.Deny(inFilename) {
		logger.Debug("not injecting; on deny list")
		// write output file and exit
		err := writeFile(guid, inFilename, inArgs, inEnvp)
		if err != nil {
			logger.Error("error when writing file", zap.Error(err))
			exitCode = 1
			return
		}
		return
	}

	cr := preload_go.BuildConfigReader(logger, os.Getenv(configSources))
	if cr == nil {
		logger.Debug("not instrumenting; no valid config specified")
		// write output file and exit
		err := writeFile(guid, inFilename, inArgs, inEnvp)
		if err != nil {
			logger.Error("error when writing file", zap.Error(err))
			exitCode = 1
			return
		}
		return
	}

	platform := telemetry.Direct
	// check to see if the environment variable DD_INJECT_SENDER_TYPE is set. If so, use its value
	if val, ok := os.LookupEnv("DD_INJECT_SENDER_TYPE"); ok {
		platform = telemetry.Platform(val)
	}
	cle := preload_go.NewCommandLineEvaluator(logger, "http://localhost/telemetry/proxy/api/v2/apmtelemetry", platform)
	p := preload_go.Processor{
		Logger:       logger,
		ConfigReader: cr,
		CLE:          cle,
		ConfigPropsFinder: preload_go.USMConfigPropsFinder{
			Logger:  logger,
			Env:     cfg.Env,
			Service: cfg.Service,
			Version: cfg.Version,
		},
	}
	updates, err := p.Parser(ctx, preload_go.ProcessInfo{FileName: inFilename, Args: inArgs, Envs: inEnvp})
	if err != nil {
		logger.Error("error when parsing", zap.Error(err))
		// write output file and exit
		err = writeFile(guid, inFilename, inArgs, inEnvp)
		if err != nil {
			logger.Error("error when writing file", zap.Error(err))
		}
		exitCode = 1
		return
	}
	logger.Debug("results", zap.String("outFilename", updates.FileName), zap.Strings("envs", security.FilterEnvs(updates.Envs)))

	// write output file
	err = writeFile(guid, updates.FileName, updates.Args, updates.Envs)
	if err != nil {
		logger.Error("error when writing file", zap.Error(err))
		exitCode = 1
	}
}

type EnvConfig struct {
	LogLevel    zapcore.Level
	OutputPaths []string
	Env         string
	Service     string
	Version     string
}

var positive = map[string]bool{
	"TRUE": true,
	"true": true,
	"1":    true,
	"Y":    true,
	"y":    true,
}

func getConfig() EnvConfig {
	logLevel := zap.InfoLevel
	if val, ok := os.LookupEnv(debugFlag); ok {
		if positive[val] {
			logLevel = zap.DebugLevel
		}
	}
	paths := []string{"stderr"}
	if val, ok := os.LookupEnv(outputPaths); ok {
		paths = strings.Split(val, ",")
	}
	return EnvConfig{
		LogLevel:    logLevel,
		OutputPaths: paths,
		Env:         os.Getenv(env),
		Service:     os.Getenv(service),
		Version:     os.Getenv(version),
	}
}

func configureLogger(cfg EnvConfig) (*zap.Logger, error) {
	logCfg := zap.NewProductionConfig()
	logCfg.Level = zap.NewAtomicLevelAt(cfg.LogLevel)
	logCfg.OutputPaths = cfg.OutputPaths
	return logCfg.Build()
}

func writeFile(guid string, outFilename string, outArgs []string, outEnvp []string) error {
	file, err := os.Create("/tmp/dd_process_info_" + guid)
	if err != nil {
		return err
	}
	defer file.Close()
	w := bufio.NewWriter(file)
	w.WriteString(outFilename)
	w.WriteString("\n\a\n")
	w.WriteString(strconv.Itoa(len(outArgs)))
	w.WriteString("\n\a\n")
	for _, v := range outArgs {
		w.WriteString(v)
		w.WriteString("\n\a\n")
	}
	w.WriteString(strconv.Itoa(len(outEnvp)))
	w.WriteString("\n\a\n")
	for _, v := range outEnvp {
		w.WriteString(v)
		w.WriteString("\n\a\n")
	}
	w.Flush()
	return nil
}
