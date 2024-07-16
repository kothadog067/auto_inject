package preload_go

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/vmihailenco/msgpack/v5"
	"go.uber.org/zap"

	"github.com/datadog/preload_go/security"
	"github.com/datadog/preload_go/telemetry"
)

const (
	configSources = "DD_CONFIG_SOURCES"
)

func InjectCmd(args []string, inEnvp []string, cfg InjectionConfig, logger *zap.Logger) error {
	ctx := context.Background()
	if len(args) < 2 {
		return fmt.Errorf("invalid number of args, at least 2 args (libc, filename) are required; got %d", len(args))
	}
	libc := LibC(args[0])
	inFilename := args[1]
	var inArgs []string
	if len(args) > 2 {
		inArgs = args[2:]
	}
	processOutputWriter := os.Stdout

	logger.Debug("arguments", zap.String("inFilename", inFilename), zap.String("libc", string(libc)), zap.Strings("envs", security.FilterEnvs(inEnvp)))

	// check to see if the inFilename is on the deny list
	if Deny(inFilename, inArgs) {
		logger.Debug("not injecting; on deny list")
		// write output file and exit
		err := writeProcessOutput(processOutputWriter, nil)
		if err != nil {
			return fmt.Errorf("error when writing file: %w", err)
		}
		return nil
	}

	// check to see if the inFilename and args comply with the user deny list patterns
	if UserIgnoredProcesses(logger, inFilename, cfg.IgnoredProcesses) {
		logger.Debug("not injecting; on user deny list")
		// write output file and exit
		err := writeProcessOutput(processOutputWriter, nil)
		if err != nil {
			return fmt.Errorf("error when writing file: %w", err)
		}
		return nil
	}

	cr := buildConfigReader(logger, cfg, os.Getenv(configSources))
	if cr == nil {
		logger.Debug("not injecting; configuration set to off")
		// write output file and exit
		err := writeProcessOutput(processOutputWriter, nil)
		if err != nil {
			return fmt.Errorf("error when writing file: %w", err)
		}
		return nil
	}

	platform := telemetry.Direct
	// check to see if the environment variable DD_INJECT_SENDER_TYPE is set. If so, use its value
	if val, ok := os.LookupEnv("DD_INJECT_SENDER_TYPE"); ok {
		platform = telemetry.Platform(val)
	}

	injectConfig := InjectConfig{
		Logger:               logger,
		TelemetryURL:         "http://localhost/telemetry/proxy/api/v2/apmtelemetry",
		ImmediateTelemetry:   false,
		Platform:             platform,
		IgnoredArguments:     cfg.IgnoredArguments,
		InstallerPackagePath: DatadogInstallerBase,
		DebRpmPackagePath:    DebRPMLibraryPath,
	}
	cle := NewCommandLineEvaluator(injectConfig)
	p := Processor{
		Logger:       logger,
		ConfigReader: cr,
		CLE:          cle,
		ConfigPropsFinder: USMConfigPropsFinder{
			Logger:            logger,
			Env:               cfg.Env,
			GenerateDDService: cfg.GenerateDDService,
		},
	}
	updates, err := p.Parser(ctx, ProcessInfo{Libc: libc, FileName: inFilename, Args: inArgs, Envs: inEnvp})
	defer func() {
		if updates.SendTelemetry != nil {
			updates.SendTelemetry()
		}
	}()
	if err != nil {
		if e := (IgnoreError{}); errors.As(err, &e) {
			logger.Debug("skipping", zap.Error(err))
		} else {
			logger.Error("error when parsing", zap.Error(err))
		}
		// write output file and exit
		e := writeProcessOutput(processOutputWriter, nil)
		if e != nil {
			logger.Error("error when writing file", zap.Error(e))
		}
		return fmt.Errorf("error when parsing: %v", err)
	}
	logger.Debug("results", zap.Strings("envs", security.FilterEnvs(EnvVarsToString(updates.EnvsToUpdate))))

	// write output file
	err = writeProcessOutput(processOutputWriter, updates.EnvsToUpdate)
	if err != nil {
		return fmt.Errorf("error when writing result: %w", err)
	}
	return nil
}

func buildConfigReader(logger *zap.Logger, cfg InjectionConfig, configSources string) ConfigReader {
	var cr ConfigReader
	// if the configSources environment variable was set, use that
	// if not, use what we have in the config file
	if configSources != "" {
		return BuildConfigReader(logger, configSources)
	}
	if cfg.ConfigSources != "" {
		cr = BuildConfigReader(logger, cfg.ConfigSources)
	} else {
		logger.Debug("no config override provided; using default config")
		cr = DefaultConfigReader{}
	}

	if cfg.ServiceConfigs != nil {
		cr = MultiServiceConfigReader{
			ServiceConfigs: cfg.ServiceConfigs,
			Default:        cr,
		}
	}
	return cr
}

type Env struct {
	Key   []byte `msgpack:"k"`
	Value []byte `msgpack:"v"`
}

type ProcessOutput struct {
	Envs []Env `msgpack:"envs"`
}

func convertEnvVarsToProcessOutput(envVars []EnvVar) ProcessOutput {
	envs := make([]Env, len(envVars))
	for i, ev := range envVars {
		envs[i] = Env{
			Key:   []byte(ev.Key),
			Value: []byte(ev.Value),
		}
	}
	return ProcessOutput{Envs: envs}
}

func writeProcessOutput(w io.Writer, envs []EnvVar) error {
	output, err := msgpack.Marshal(convertEnvVarsToProcessOutput(envs))
	if err != nil {
		return err
	}
	_, err = w.Write(output)
	return err
}
