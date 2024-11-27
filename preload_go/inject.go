package preload_go

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"

	"go.uber.org/zap"

	"github.com/hashicorp/go-version"

	"github.com/datadog/preload_go/configurablepolicies"

	"github.com/datadog/preload_go/libraryrequirements"
	"github.com/datadog/preload_go/security"
)

func InjectFromParentProcess(cfg InjectionConfig, logger *zap.Logger, outputWritten *atomic.Bool, libcVersion string, language string, languageVersion string) error {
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
	libc := formatLibc(libcVersion)
	var cmdlineLanguage CmdlineLanguage
	version, err := version.NewVersion(languageVersion)
	if err == nil {
		cmdlineLanguage = CmdlineLanguage{Language: language, Version: version}
	} else if language == "jvm" {
		cmdlineLanguage = CmdlineLanguage{Language: language}
	}

	return InjectCmd(Process{
		libc: libc,
		exe:  parentCmd,
		args: parentArgs,
		envs: parentEnvs,
	}, cfg, logger, outputWritten, cmdlineLanguage)
}

func formatLibc(libcVersion string) libraryrequirements.LibC {
	if libcVersion == "musl" {
		return libraryrequirements.LibC("musl:")
	}
	return libraryrequirements.LibC(strings.Replace(libcVersion, " ", ":", 1))
}

type Process struct {
	libc libraryrequirements.LibC
	// Executable absolute path
	exe string
	// Argv array
	args []string
	// Envp array
	envs []string
}

func InjectCmd(process Process, cfg InjectionConfig, logger *zap.Logger, outputWritten *atomic.Bool, cmdlineLanguage CmdlineLanguage) error {
	ctx := context.Background()
	processOutputWriter := os.Stdout
	if process.exe == "" {
		return fmt.Errorf("invalid empty cmd")
	}

	decision := configurablepolicies.Default
	policies, err := configurablepolicies.ReadPolicies()
	if err != nil {
		logger.Error("failed to read enablement rules", zap.Error(err))
	} else {
		decision, err = configurablepolicies.MatchPolicies(policies, &configurablepolicies.ProcessProperties{
			Exe:  process.exe,
			Args: process.args,
		})
		if err != nil {
			logger.Error("failed to enablement match rules", zap.Error(err))
		}
	}

	cle := NewCommandLineEvaluator(logger, InjectConfig{
		TelemetryURL:         agentURLFromEnv(logger),
		ImmediateTelemetry:   false,
		Platform:             PlatformFromEnv(),
		IgnoredArguments:     cfg.IgnoredArguments,
		InstallerPackagePath: DatadogInstallerBase,
		DebRpmPackagePath:    DebRPMLibraryPath,
	}, cmdlineLanguage)

	switch decision {
	case configurablepolicies.Default:
		logger.Debug("arguments", zap.String("inFilename", process.exe), zap.String("libc", string(process.libc)), zap.Strings("envs", security.FilterEnvs(process.envs)))
		// check to see if the inFilename is on the deny list
		if denied, outputEnvs := processDenied(logger, cle, process); denied {
			return writeProcessOutput(processOutputWriter, outputEnvs, outputWritten)
		}
		// check to see if the inFilename and args comply with the user deny list patterns
		if UserIgnoredProcesses(logger, process.exe, cfg.IgnoredProcesses) {
			logger.Debug("not injecting; on user deny list")
			// write output file and exit
			err := writeProcessOutput(processOutputWriter, nil, outputWritten)
			if err != nil {
				return fmt.Errorf("error when writing file: %w", err)
			}
			return nil
		}
	case configurablepolicies.Deny:
		return writeProcessOutput(processOutputWriter, nil, outputWritten)
	case configurablepolicies.Allow:
		cle.IC.ShortcutDefaultDenyLists = true
	}

	p := Processor{
		Logger: logger,
		Config: cfg.LibraryConfig,
		CLE:    cle,
		ConfigPropsFinder: USMConfigPropsFinder{
			Logger: logger,
			Env:    cfg.Env,
		},
	}
	updates, err := p.Parser(ctx, ProcessInfo{Libc: process.libc, FileName: process.exe, Args: process.args, Envs: process.envs, CmdlineLanguage: cmdlineLanguage})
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

	// write output file
	err = writeProcessOutput(processOutputWriter, updates.EnvsToUpdate, outputWritten)
	if err != nil {
		return fmt.Errorf("error when writing result: %w", err)
	}
	return nil
}

func processDenied(logger *zap.Logger, cle CommandLineEvaluator, process Process) (bool, []EnvVar) {
	if overrideAndForceInjection(process.envs) {
		return false, nil
	}
	denyInfo := Deny(cle, process.exe, process.args)
	if !denyInfo.Deny {
		return false, nil
	}
	logger.Debug("not injecting; on deny list", zap.String("reason", string(denyInfo.Reason)), zap.String("match", denyInfo.Match))
	var injectedEnvVariables []EnvVar
	if denyInfo.BlockChildren {
		injectedEnvVariables = append(injectedEnvVariables, EnvVar{
			Key:   "DD_INSTRUMENT_SERVICE_WITH_APM",
			Value: "false",
		})
	}
	return true, injectedEnvVariables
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
