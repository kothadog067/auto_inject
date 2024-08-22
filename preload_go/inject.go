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
)

func InjectCmd(args []string, inEnvp []string, cfg InjectionConfig, logger *zap.Logger) error {
	ctx := context.Background()
	if len(args) < 1 {
		return fmt.Errorf("invalid number of args, at least 1 args (filename) is required; got %d", len(args))
	}
	// todo
	libc := LibC("2.17")
	inFilename := args[0]
	var inArgs []string
	if len(args) > 1 {
		inArgs = args[1:]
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

	injectConfig := InjectConfig{
		TelemetryURL:         agentURLFromEnv(logger),
		ImmediateTelemetry:   false,
		Platform:             PlatformFromEnv(),
		IgnoredArguments:     cfg.IgnoredArguments,
		InstallerPackagePath: DatadogInstallerBase,
		DebRpmPackagePath:    DebRPMLibraryPath,
	}

	cle := NewCommandLineEvaluator(logger, injectConfig)

	p := Processor{
		Logger: logger,
		Config: cfg.LibraryConfig,
		CLE:    cle,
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

type ProcessOutput [][2][]byte

func convertEnvVarsToProcessOutput(envVars []EnvVar) ProcessOutput {
	envs := make([][2][]byte, len(envVars))
	for i, ev := range envVars {
		envs[i] = [2][]byte{[]byte(ev.Key), []byte(ev.Value)}
	}
	return envs
}

func writeProcessOutput(w io.Writer, envs []EnvVar) error {
	output, err := msgpack.Marshal(convertEnvVarsToProcessOutput(envs))
	if err != nil {
		return err
	}
	_, err = w.Write(output)
	return err
}
