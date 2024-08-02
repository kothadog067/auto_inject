package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/datadog/preload_go/security"
	"github.com/datadog/preload_go/telemetry"
	"github.com/vmihailenco/msgpack/v5"
	"io"
	"os"
	"strconv"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/datadog/preload_go"
)

const (
	debug             = "DD_APM_INSTRUMENTATION_DEBUG"
	outputPaths       = "DD_APM_INSTRUMENTATION_OUTPUT_PATHS"
	ignoredProcesses  = "DD_IGNORED_PROCESSES"
	javaIgnoredArgs   = "DD_JAVA_IGNORED_ARGS"
	dotnetIgnoredArgs = "DD_DOTNET_IGNORED_ARGS"
	nodeIgnoredArgs   = "DD_NODE_IGNORED_ARGS"
	rubyIgnoredArgs   = "DD_RUBY_IGNORED_ARGS"
	pythonIgnoredArgs = "DD_PYTHON_IGNORED_ARGS"
	generateDDService = "DD_GENERATE_DD_SERVICE"
)

//go:generate go run ../deny_builder

func main() {
	exitCode := 0           // default state
	defer os.Exit(exitCode) // runs last
	cfg := preload_go.GetConfig("/etc/datadog-agent/inject/host_config.yaml")

	// if the debug, output paths or ignored processes environment variables are set (most likely
	// because we are running inside a docker container), override what's in the config.
	if val, ok := os.LookupEnv(debug); ok {
		if !preload_go.FalseFlags[val] {
			cfg.LogLevel = "debug"
		}
	}
	if val, ok := os.LookupEnv(outputPaths); ok {
		cfg.OutputPaths = []string{val}
	}
	if val, ok := os.LookupEnv(ignoredProcesses); ok {
		cfg.IgnoredProcesses = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(javaIgnoredArgs); ok {
		cfg.IgnoredArguments.Java = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(dotnetIgnoredArgs); ok {
		cfg.IgnoredArguments.DotNet = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(nodeIgnoredArgs); ok {
		cfg.IgnoredArguments.Node = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(rubyIgnoredArgs); ok {
		cfg.IgnoredArguments.Ruby = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(pythonIgnoredArgs); ok {
		cfg.IgnoredArguments.Python = strings.Split(val, ",")
	}
	if val, ok := os.LookupEnv(generateDDService); ok {
		if generate, err := strconv.ParseBool(val); err == nil {
			cfg.GenerateDDService = generate
		}
	}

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
		logger.Error("should have at least 1 arg (subcommand); exiting")
		exitCode = 1
		return
	}

	ctx := context.Background()

	// the host injector can be invoked within a docker container if a subprocess is instrumented, in which case
	// the sender type env var is set to "docker"
	platform := preload_go.PlatformNone
	if val, ok := os.LookupEnv("DD_INJECT_SENDER_TYPE"); ok {
		switch val {
		case "docker":
			platform = preload_go.PlatformDocker
		case "k8s":
			platform = preload_go.PlatformK8s
		default:
			logger.Warn("unknown platform", zap.String("platform", val))
		}
	}

	tc := preload_go.NewTelemetryClient(
		logger,
		[]string{
			fmt.Sprintf("injector_version:%s", preload_go.InjectorVersion),
			fmt.Sprintf("platform:%s", platform),
		},
	)
	defer func() {
		if err := tc.Flush(ctx); err != nil {
			logger.Error("error sending telemetry", zap.Error(err))
		}
	}()

	cmd := os.Args[1]
	switch cmd {
	case "inject":
		err := InjectCmd(os.Args[2:], os.Environ(), os.Stdout, cfg, logger, tc)
		if err != nil {
			logger.Error("error injecting", zap.Error(err))
			exitCode = 1
		}
	default:
		logger.Error("unknown subcommand", zap.String("cmd", cmd))
	}
}

func configureLogger(cfg preload_go.InjectionConfig) (*zap.Logger, error) {
	if strings.EqualFold(cfg.LogLevel, "off") {
		return zap.NewNop(), nil
	}
	logCfg := zap.NewProductionConfig()
	level, err := zapcore.ParseLevel(cfg.LogLevel)
	if err != nil {
		return nil, err
	}
	logCfg.Level = zap.NewAtomicLevelAt(level)
	logCfg.OutputPaths = cfg.OutputPaths
	return logCfg.Build()
}

// InjectCmd takes the args and envs from the command line and writes the env vars that need to be updated to out
func InjectCmd(injectArgs []string, envs []string, out io.Writer, ic preload_go.InjectionConfig, logger *zap.Logger, tc preload_go.TelemetryClientInterface) (err error) {
	if len(injectArgs) < 2 {
		e := writeProcessOutput(out, nil)
		if e != nil {
			logger.Error("error when writing file", zap.Error(e))
		}
		return fmt.Errorf("invalid number of inject args, at least 2 args (libc, execName, args...) are required; got %d args", len(injectArgs))
	}

	libc := preload_go.LibC(injectArgs[0])
	execName := injectArgs[1]
	var procArgs []string
	if len(injectArgs) >= 2 {
		procArgs = injectArgs[2:]
	}
	logger.Debug("input", zap.String("execName", execName), zap.Strings("args", procArgs), zap.String("libc", string(libc)), zap.Strings("envs", security.FilterEnvs(envs)))

	res, err := preload_go.Inject(logger, ic, preload_go.ProcInfo{FileName: execName, Args: procArgs, Envs: envs, Libc: libc})
	ti := telemetry.TelemetryInfo{}
	if err != nil {
		// write empty output file
		e := writeProcessOutput(out, nil)
		if e != nil {
			logger.Error("error when writing file", zap.Error(e))
		}
		if e := (preload_go.MissingLanguageError{}); errors.As(err, &e) {
			ti.Ti.Language = e.LibraryInfo.Name
			tc.Incr(ti, "inject.skip", 1, []string{"reason:" + "library_not_installed"})
			return
		}

		if e := (preload_go.IgnoreError{}); errors.As(err, &e) {
			// for performance, only emit telemetry for non-builtin ignores
			if e.Reason == preload_go.IgnoreReasonBuiltinProc {
				return
			}
			ti.Ti.Language = e.LibraryInfo.Name
			ti.Ti.TracerVersion = e.LibraryInfo.Version
			tc.Incr(ti, "inject.skip", 1, []string{"reason:" + e.ReasonTag()})
			return
		}
		if e := (preload_go.InjectError{}); errors.As(err, &e) {
			ti.Ti.Language = e.LibraryInfo.Name
			ti.Ti.TracerVersion = e.LibraryInfo.Version
			ti.Si.Service = e.ServiceInfo.Name
			ti.Si.Env = e.ServiceInfo.Env
			ti.Si.Version = e.ServiceInfo.Version
			tc.Incr(ti, "inject.error", 1, []string{fmt.Sprintf("reason:%v", e)})
			return
		}
		tc.Incr(ti, "inject.error", 1, []string{"reason:none"})
		return
	}

	logger.Debug("results", zap.Strings("envs", security.FilterEnvs(preload_go.EnvVarsToString(res.EnvsToUpdate))))
	ti.Ti = telemetry.TracerInfo{
		Language:      res.LibraryInfo.Name,
		TracerVersion: res.LibraryInfo.Version,
	}
	ti.Si = telemetry.ServiceInfo{
		Service: res.ServiceInfo.Name,
		Env:     res.ServiceInfo.Env,
		Version: res.ServiceInfo.Version,
	}
	// write output file
	err = writeProcessOutput(out, res.EnvsToUpdate)
	if err != nil {
		return fmt.Errorf("error when writing result: %w", err)
	}
	tc.Incr(ti, "inject.success", 1, nil)
	return nil
}

func writeProcessOutput(w io.Writer, envs []preload_go.EnvVar) error {
	output, err := msgpack.Marshal(convertEnvVarsToProcessOutput(envs))
	if err != nil {
		return err
	}
	_, err = w.Write(output)
	return err
}

type ProcessOutput struct {
	Envs []preload_go.Env `msgpack:"envs"`
}

func convertEnvVarsToProcessOutput(envVars []preload_go.EnvVar) ProcessOutput {
	envs := make([]preload_go.Env, len(envVars))
	for i, ev := range envVars {
		envs[i] = preload_go.Env{
			Key:   []byte(ev.Key),
			Value: []byte(ev.Value),
		}
	}
	return ProcessOutput{Envs: envs}
}
