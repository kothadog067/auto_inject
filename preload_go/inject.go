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
	"path/filepath"
	"strings"
	"sync/atomic"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/libraryrequirements"
	"github.com/datadog/preload_go/security"
)

func InjectFromParentProcess(cfg InjectionConfig, logger *zap.Logger, outputWritten *atomic.Bool) error {
	ppid := os.Getppid()
	parentCmd, err := GetParentCmd(ppid)
	if err != nil {
		return fmt.Errorf("failed to get parent cmd: %w", err)
	}
	parentArgs, err := GetParentArgs(ppid)
	if err != nil {
		return fmt.Errorf("failed to get parent args: %w", err)
	}
	parentEnvs, err := GetParentEnvs(ppid)
	if err != nil {
		return fmt.Errorf("failed to get parent envs: %w", err)
	}
	libc, err := GetLibcVersion(ppid)
	if err != nil {
		return fmt.Errorf("failed to get libc version: %w", err)
	}
	injectInfoFile, err := getParentInjectInfoFile(ppid)
	if err != nil {
		return fmt.Errorf("Failed to get open parent inject info: %w", err)
	}
	defer injectInfoFile.Close()

	return InjectCmd(Process{
		libc:           libc,
		cmd:            parentCmd,
		args:           parentArgs,
		envs:           parentEnvs,
		injectInfoFile: injectInfoFile,
	}, cfg, logger, outputWritten)
}

type Process struct {
	libc           libraryrequirements.LibC
	cmd            string
	args           []string
	envs           []string
	injectInfoFile *os.File
}

func InjectCmd(process Process, cfg InjectionConfig, logger *zap.Logger, outputWritten *atomic.Bool) error {
	ctx := context.Background()
	processOutputWriter := os.Stdout
	if process.cmd == "" {
		return fmt.Errorf("invalid empty cmd")
	}

	logger.Debug("arguments", zap.String("inFilename", process.cmd), zap.String("libc", string(process.libc)), zap.Strings("envs", security.FilterEnvs(process.envs)))
	// check to see if the inFilename is on the deny list
	if Deny(process.cmd, process.args) {
		logger.Debug("not injecting; on deny list")
		// write output file and exit
		err := writeProcessOutput(processOutputWriter, nil, outputWritten)
		if err != nil {
			return fmt.Errorf("error when writing file: %w", err)
		}
		return nil
	}

	// check to see if the inFilename and args comply with the user deny list patterns
	if UserIgnoredProcesses(logger, process.cmd, cfg.IgnoredProcesses) {
		logger.Debug("not injecting; on user deny list")
		// write output file and exit
		err := writeProcessOutput(processOutputWriter, nil, outputWritten)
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
	updates, err := p.Parser(ctx, ProcessInfo{Libc: process.libc, FileName: process.cmd, Args: process.args, Envs: process.envs})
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
		e := writeProcessOutput(processOutputWriter, nil, outputWritten)
		if e != nil {
			logger.Error("error when writing file", zap.Error(e))
		}
		return fmt.Errorf("error when parsing: %v", err)
	}
	logger.Debug("results", zap.Strings("envs", security.FilterEnvs(EnvVarsToString(updates.EnvsToUpdate))))

	if process.injectInfoFile != nil {
		// write process tracking file
		err = trackProcess(
			process.injectInfoFile,
			updates.Lang.Name(),
			security.FilterEnvs(EnvVarsToString(updates.EnvsToUpdate)),
			updates.Lang.InstallationLocation(),
		)
		if err != nil {
			// don't block the injection if we can't track the process
			logger.Error("error when tracking process", zap.Error(err))
		}
	}

	// write output file
	err = writeProcessOutput(processOutputWriter, updates.EnvsToUpdate, outputWritten)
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
	buf = encodeLength(buf, len(s)+1)
	buf = append(buf, s...)
	// zero terminate the string so we can pass it directly to setenv
	buf = append(buf, 0)
	return buf
}

func encodeLength(buf []byte, len int) []byte {
	return binary.BigEndian.AppendUint64(buf, uint64(len))
}

func writeProcessOutput(w io.Writer, envs []EnvVar, outputWritten *atomic.Bool) error {
	output := encodeEnvVars(envs)
	_, err := w.Write(output)
	if err != nil {
		return err
	}
	outputWritten.Store(true)
	return nil
}

func getLibcVersion(fs fs.FS, ppid int) (libraryrequirements.LibC, error) {
	f, err := fs.Open(fmt.Sprintf("proc/%d/maps", ppid))
	if err != nil {
		return "", err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "libc.so.6") || strings.Contains(line, "/libc-2.") || strings.Contains(line, "linux-gnu/libc") {
			// TODO: properly get the glibc version
			// It's hard to do without performance consequences, but the version is written as a string inside the file.
			// We could read it and cache the result on disk for subsequent runs.
			// Hardcoding to 2.17 is a good enough solution for now, as it's the default libc of the oldest supported OS
			// (CentOS 7) and as the only language depending on it, PHP, requires at least glibc 2.17.
			return libraryrequirements.LibC("glibc:2.17"), nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return libraryrequirements.LibC("musl:"), nil // Default to musl

}

func GetLibcVersion(ppid int) (libraryrequirements.LibC, error) {
	return getLibcVersion(os.DirFS("/"), ppid)
}

func GetParentCmd(ppid int) (string, error) {
	return os.Readlink(fmt.Sprintf("/proc/%v/exe", ppid))
}

func GetParentArgs(ppid int) ([]string, error) {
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

func GetParentEnvs(ppid int) ([]string, error) {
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

func getParentInjectInfoFile(ppid int) (*os.File, error) {
	parentFdDir := fmt.Sprintf("/proc/%v/fd", ppid)
	parentFds, err := os.ReadDir(parentFdDir)
	if err != nil {
		return nil, err
	}

	injectInfoPath := ""
	for _, fdEntry := range parentFds {
		entryPath := filepath.Join(parentFdDir, fdEntry.Name())
		link, err := os.Readlink(entryPath)
		if err != nil {
			return nil, err
		}
		if strings.Contains(link, "dd_process_inject_info.msgpack") {
			injectInfoPath = entryPath
		}
	}
	if injectInfoPath == "" {
		return nil, fmt.Errorf("failed to find the inject info file in the parent open FDs")
	}
	return os.OpenFile(injectInfoPath, os.O_WRONLY|os.O_TRUNC, 0)
}
