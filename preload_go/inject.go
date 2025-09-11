//go:build linux

package preload_go

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"sync/atomic"

	"github.com/datadog/preload_go/config"

	"go.uber.org/zap"

	"github.com/hashicorp/go-version"

	"github.com/datadog/preload_go/common"
	"github.com/datadog/preload_go/configurablepolicies"
	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/inject"
	"github.com/datadog/preload_go/processor"
	"github.com/datadog/preload_go/security"
	"github.com/datadog/preload_go/skiprules/general"
	"github.com/datadog/preload_go/telemetry"
)

func InjectFromParentProcess(cfg config.InjectionConfig, logger *zap.Logger, outputWritten *atomic.Bool, libcVersion string, language string, languageVersion string, runtimeID string) error {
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
	libc := inject.LibCFromString(libcVersion)
	var cmdlineLanguage inject.CmdlineLanguage
	version, err := version.NewVersion(languageVersion)
	if err == nil {
		cmdlineLanguage = inject.CmdlineLanguage{Language: language, Version: version}
	} else {
		cmdlineLanguage = inject.CmdlineLanguage{Language: language}
	}

	return InjectCmd(inject.Process{
		Libc:            libc,
		FileName:        parentCmd,
		Args:            parentArgs,
		Envs:            parentEnvs,
		CmdlineLanguage: cmdlineLanguage,
		RuntimeID:       runtimeID,
	}, cfg, logger, outputWritten, cmdlineLanguage)
}

func InjectCmd(process inject.Process, cfg config.InjectionConfig, logger *zap.Logger, outputWritten *atomic.Bool, cmdlineLanguage inject.CmdlineLanguage) error {
	ctx := context.Background()
	processOutputWriter := os.Stdout
	if process.FileName == "" {
		return fmt.Errorf("invalid empty cmd")
	}

	decision := configurablepolicies.Default
	policies, err := configurablepolicies.ReadPolicies()
	if err != nil {
		logger.Error("failed to read enablement rules", zap.Error(err))
	} else {
		decision, err = configurablepolicies.MatchPolicies(policies, &configurablepolicies.ProcessProperties{
			Exe:  process.FileName,
			Args: process.Args,
		})
		if err != nil {
			logger.Error("failed to enablement match rules", zap.Error(err))
		}
	}

	injectConfig := inject.Config{
		ImmediateTelemetry:   false,
		Platform:             telemetry.PlatformFromEnv(),
		InstallerPackagePath: common.DatadogInstallerBase,
		DebRpmPackagePath:    common.DebRPMLibraryPath,
		Logger:               logger,
	}
	cle, langMatched := NewCommandLineEvaluator(injectConfig, cmdlineLanguage)

	switch decision {
	case configurablepolicies.Default:
		logger.Debug("arguments",
			zap.String("inFilename", process.FileName),
			zap.String("libc", string(process.Libc)),
			zap.Strings("args", process.Args),
			zap.Strings("envs", security.FilterEnvs(process.Envs)),
		)
		// check to see if the inFilename is on the deny list
		if denied, outputEnvs := processDenied(logger, langMatched, process); denied {
			return writeProcessOutput(processOutputWriter, outputEnvs, outputWritten)
		}
	case configurablepolicies.Deny:
		return writeProcessOutput(processOutputWriter, nil, outputWritten)
	case configurablepolicies.Allow:
		cle.IC.ShortcutDefaultDenyLists = true
	}
	if !langMatched {
		return writeProcessOutput(processOutputWriter, nil, outputWritten)
	}

	updates, err := cle.Process(ctx, process)

	defer func() {
		if updates.SendTelemetry != nil {
			updates.SendTelemetry()
		}
	}()
	if err != nil {
		ignoreErr := false
		if e := (processor.IgnoreError{}); errors.As(err, &e) {
			ignoreErr = true
			logger.Debug("skipping", zap.Error(err))
		} else {
			logger.Error("error when parsing", zap.Error(err))
		}
		// write output file and exit
		e := writeProcessOutput(processOutputWriter, nil, outputWritten)
		if e != nil {
			logger.Error("error when writing file", zap.Error(e))
		}

		if ignoreErr {
			return nil
		}

		return fmt.Errorf("error when parsing: %v", err)
	}
	logger.Debug("results", zap.Strings("envs", security.FilterEnvs(env.ToString(updates.EnvsToUpdate))))

	// write output file
	err = writeProcessOutput(processOutputWriter, updates.EnvsToUpdate, outputWritten)
	if err != nil {
		return fmt.Errorf("error when writing result: %w", err)
	}
	return nil
}

func processDenied(logger *zap.Logger, langMatched bool, process inject.Process) (bool, []env.Var) {
	// Check for force injection override
	if general.CheckOverrideForceInjection(process.Envs) {
		return false, nil
	}
	
	// Check for skip injection override
	if general.CheckOverrideSkipInjection(process.Envs) {
		logger.Debug("skipping injection due to override environment variable")
		return true, []env.Var{{Key: "DD_INSTRUMENT_SERVICE_WITH_APM", Value: "false"}}
	}
	
	// Use new centralized deny logic
	denyInfo := general.DenyCentralized(langMatched, process.FileName, process.Args)
	if !denyInfo.Deny {
		return false, nil
	}
	logger.Debug("not injecting; on deny list", zap.String("reason", string(denyInfo.Reason)), zap.String("match", denyInfo.Match))
	var injectedEnvVariables []env.Var
	if denyInfo.BlockChildren {
		injectedEnvVariables = append(injectedEnvVariables, env.Var{
			Key:   "DD_INSTRUMENT_SERVICE_WITH_APM",
			Value: "false",
		})
	}
	return true, injectedEnvVariables
}

func encodeEnvVars(envVars []env.Var) []byte {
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

func writeProcessOutput(w io.Writer, envs []env.Var, outputWritten *atomic.Bool) error {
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
