package preload_go

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/security"
)

func InjectCmd(args []string, inEnvp []string, libc LibC, cfg InjectionConfig, logger *zap.Logger) error {
	ctx := context.Background()
	if len(args) < 1 {
		return fmt.Errorf("invalid number of args, at least 1 args (filename) is required; got %d", len(args))
	}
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

func encodeEnvVars(envVars []EnvVar) []byte {
	output := []byte{}
	output = encodeLength(output, len(envVars))
	for _, envVar := range envVars {
		output = encodeString(output, envVar.Key)
		output = encodeString(output, envVar.Value)
	}
	return output
}

func encodeString(buf []byte, s string) []byte {
	buf = encodeLength(buf, len(s) + 1)
	buf = append(buf, s...)
	// zero terminate the string so we can pass it directly to setenv
	buf = append(buf, 0)
	return buf
}

func encodeLength(buf []byte, len int) []byte {
	return binary.BigEndian.AppendUint64(buf, uint64(len))
}

func writeProcessOutput(w io.Writer, envs []EnvVar) error {
	output := encodeEnvVars(envs)
	_, err := w.Write(output)
	return err
}

func getLibcVersion(fs fs.FS, ppid int) (LibC, error) {
	f, err := fs.Open(fmt.Sprintf("proc/%d/maps", ppid))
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

func GetLibcVersion() (LibC, error) {
	return getLibcVersion(os.DirFS("/"), os.Getppid())
}

func GetParentCmd() (string, error) {
	ppid := os.Getppid()
	return os.Readlink(fmt.Sprintf("/proc/%v/exe", ppid))
}

func GetParentArgs() ([]string, error) {
	parentArgFile, err := os.Open(fmt.Sprintf("/proc/%v/cmdline", os.Getppid()))
	if err != nil {
		return nil, err
	}
	defer parentArgFile.Close()
	rawArgs, err := io.ReadAll(parentArgFile)
	if err != nil {
		return nil, err
	}
	return parseNullSeparatedBytes(rawArgs), nil
}

func GetParentEnvs() ([]string, error) {
	ppid := os.Getppid()
	parentEnvFile, err := os.Open(fmt.Sprintf("/proc/%v/environ", ppid))
	if err != nil {
		return nil, err
	}
	defer parentEnvFile.Close()
	rawEnvs, err := io.ReadAll(parentEnvFile)
	if err != nil {
		return nil, err
	}
	return parseNullSeparatedBytes(rawEnvs), nil
}

// parseZeroSeparatedBytes parses the format of how argv and envp are stored in /proc
// The format is <arg0>\0 <arg1>\0
func parseNullSeparatedBytes(b []byte) []string {
	strs := []string{}
	data := b
	for {
		item, rest, found := bytes.Cut(data, []byte{0})
		if !found {
			break
		}
		strs = append(strs, string(item))
		data = rest
	}
	return strs
}
