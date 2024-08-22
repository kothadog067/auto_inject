package preload_go

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/vmihailenco/msgpack/v5"
	"go.uber.org/zap"

	"github.com/datadog/preload_go/security"
)

func InjectCmd(args []string, inEnvp []string, cfg InjectionConfig, logger *zap.Logger) error {
	ctx := context.Background()
	libc, err := getLibcVersion()
	if err != nil {
		return fmt.Errorf("error when getting libc version: %w", err)
	}
	inFilename, err := getProcessExecutablePath()
	if err != nil {
		return fmt.Errorf("error when getting process executable path: %w", err)
	}
	var inArgs []string
	if len(args) > 2 {
		// Kept for backwards compatibility
		// TODO: start from 0 once the C code doesn't send arguments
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

func getProcessExecutablePath() (string, error) {
	return os.Readlink(
		fmt.Sprintf(
			"/proc/%d/exe",
			os.Getppid(), // Parent PID: the process we are injecting into
		),
	)
}

func getLibcVersion() (LibC, error) {
	f, err := os.Open(fmt.Sprintf("/proc/%d/maps", os.Getppid()))
	if err != nil {
		return "", err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "libc.so.6") {
			// TODO: properly get the glibc version
			// It's hard to do without performance consequences, but the version is written as a string inside the file.
			// We could read it and cache the result on disk for subsequent runs.
			// Hardcoding to 2.17 is a good enough solution for now, as it's the default libc of the oldest supported OS
			// (CentOS 7) and as the only language depending on it, PHP, requires at least glibc 2.17.
			return LibC("glibc:2.17"), nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return LibC("musl:"), nil // Default to musl
}
