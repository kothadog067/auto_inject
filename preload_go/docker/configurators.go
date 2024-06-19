package docker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/datadog/preload_go/telemetry"

	"github.com/opencontainers/runtime-spec/specs-go"
	"go.uber.org/zap"

	"github.com/datadog/preload_go"
)

var (
	libgccLocations = []string{
		"/lib/libgcc_s.so.1",
		"/usr/lib/libgcc_s.so.1",
	}
	NoLibgccErr = errors.New("libgcc not found on system, not injecting preload library")
)

type DefaultConfigurator struct {
	Cfg               Config
	ConfigReader      preload_go.ConfigReader
	Logger            *zap.Logger
	CLE               preload_go.CommandLineEvaluator
	ConfigPropsFinder preload_go.ConfigPropsFinder
}

func (d DefaultConfigurator) Config(ctx context.Context, args []string, envVars []string, findFile preload_go.FileFinder) (ConfigUpdates, error) {
	fileName := ""
	if len(args) > 0 {
		fileName = args[0]
	}
	pi := preload_go.ProcessInfo{
		FileName: fileName,
		Args:     args,
		Envs:     envVars,
		FindFile: findFile,
	}
	props, err := d.ConfigPropsFinder.FindEnvAndService(pi)
	if err != nil {
		return ConfigUpdates{}, err
	}

	pir, err := d.CLE.Process(ctx, props, pi, d.ConfigReader)
	if err != nil {
		return ConfigUpdates{}, err
	}

	if !pir.Found {
		return d.addInjectionToContainer(props, args, envVars, findFile)
	}

	return d.addTracingToContainer(props, pir)
}

func (d DefaultConfigurator) addTracingToContainer(props preload_go.ConfigProps, pir preload_go.ProcessInfoResult) (ConfigUpdates, error) {
	additionalEnvs := maybeAddVars(props, pir.Envs)

	// the context that auto_inject_runc runs in means it doesn't see the local machine's
	// env var, but it can read /etc/environment
	etcEnvVarContent := d.readEtcEnv()
	if etcEnvVarContent != "" {
		additionalEnvs = append(additionalEnvs, maybeAddOtherProductVars(etcEnvVarContent, pir.Envs)...)
	}

	// if we instrument, then we don't need to mount the preload library, just the tracing libraries!
	updates := ConfigUpdates{
		NewArgs:          pir.Args,
		NewEnvs:          append(pir.Envs, additionalEnvs...),
		AdditionalMounts: []specs.Mount{},
	}

	// add a mount for the old deb and rpm paths if it exists
	if d.existsNoOpening(debRPMMount.Source) {
		updates.AdditionalMounts = append(updates.AdditionalMounts, debRPMMount)
	}

	// add a mount for the installer libraries if they exist
	if d.existsNoOpening(preload_go.DatadogInstallerBase) {
		updates.AdditionalMounts = append(updates.AdditionalMounts, installerMount)
	}
	// add a mount & env var for the unix domain socket if it exists
	// as it may be in a different location than the apmMount
	if d.existsNoOpening(preload_go.UnixDomainSocketPath) {
		updates.NewEnvs = append(updates.NewEnvs, fmt.Sprintf("%s=%s", preload_go.UnixDomainSocketEnvVar, preload_go.UnixDomainSocketPath))
		updates.AdditionalMounts = append(updates.AdditionalMounts, unixDomainMount)
	} else {
		d.Logger.Debug("no unix domain socket at " + preload_go.UnixDomainSocketPath + " not mounting")
	}
	// add a mount & env var for the dsd socket if it exists
	// (won't exist for agent container or for a misconfigured agent)
	if d.existsNoOpening(preload_go.DogstatsDSocketPath) {
		updates.NewEnvs = append(updates.NewEnvs, fmt.Sprintf("%s=%s", preload_go.DogstatsDSocketEnvVar, preload_go.DogstatsDSocketPath))
		updates.AdditionalMounts = append(updates.AdditionalMounts, dsdMount)
	} else {
		d.Logger.Debug("no dsd socket at " + preload_go.DogstatsDSocketPath + " not mounting")
	}
	return updates, nil
}

var (
	dsdMount = specs.Mount{
		Destination: preload_go.DogstatsDSocketPath,
		Type:        "none",
		Source:      preload_go.DogstatsDSocketPath,
		Options:     []string{"bind"},
	}
	unixDomainMount = specs.Mount{
		Destination: preload_go.UnixDomainSocketPath,
		Type:        "none",
		Source:      preload_go.UnixDomainSocketPath,
		Options:     []string{"bind"},
	}
	debRPMMount = specs.Mount{
		Destination: preload_go.DebRPMBasePath,
		Type:        "none",
		Source:      preload_go.DebRPMBasePath,
		Options:     []string{"bind", "ro"},
	}
	ldSoPreloadMount = specs.Mount{
		Destination: "/etc/ld.so.preload",
		Type:        "none",
		Source:      preload_go.BinaryInstallPath + "/ld.so.preload",
		Options:     []string{"bind", "ro"},
	}
	installerMount = specs.Mount{
		Destination: preload_go.DatadogInstallerBase,
		Type:        "none",
		Source:      preload_go.DatadogInstallerBase,
		Options:     []string{"bind", "ro"},
	}
)

// exists uses a preload_go.FileFinder instance to check if a file exists.
// It returns true if the file exists, false otherwise. It also takes care
// of closing the file if it is found.
//
// This function is intended as a temporary refactoring. A more extensive refactoring
// should be applied to FileFinder so that we can use stat instead of opening a
// file and closing it immediately.
func exists(findFile preload_go.FileFinder, name string) bool {
	f, _ := findFile(name)
	if f != nil {
		f.Close()
		return true
	}
	return false
}

// existsNoOpening uses os.Stat to check if a file exists.
func (d DefaultConfigurator) existsNoOpening(path string) bool {
	_, err := os.Stat(path)
	if err == nil {
		return true
	} else if os.IsNotExist(err) {
		d.Logger.Debug(fmt.Sprintf("no path %s: mount skipped", path))
	} else {
		d.Logger.Debug("error checking for path", zap.Error(err))
	}
	return false
}

func findLibGcc(findFile preload_go.FileFinder) bool {
	for _, loc := range libgccLocations {
		if exists(findFile, loc) {
			return true
		}
	}
	return false
}

func (d DefaultConfigurator) addInjectionToContainer(props preload_go.ConfigProps, args []string, envVars []string, findFile preload_go.FileFinder) (ConfigUpdates, error) {
	// if we don't find a known process name, mount the preload library and the tracer libraries and hope for the best.
	// alpine is special. It uses musl, which is a different libc implementation than other linux distros that use
	// glibc.
	// For musl*, use the LD_PRELOAD environment variable to inject the preload library.
	// For glibc, use /etc/ld.so.preload.
	// check if this is alpine or not
	// * the preload library has a hard dependency on libgcc, we only inject if we detect it on the system.
	isAlpine := exists(findFile, "/etc/alpine-release")

	injectMounts := []specs.Mount{}
	additionalEnvs := []string{}

	// add a mount for the old deb and rpm paths if it exists
	if d.existsNoOpening(debRPMMount.Source) {
		injectMounts = append(injectMounts, debRPMMount)
	}

	// add a mount for the installer libraries if they exist
	if d.existsNoOpening(preload_go.DatadogInstallerBase) {
		injectMounts = append(injectMounts, installerMount)
	}
	// add a mount & env var for the unix domain socket if it exists
	// as it may be in a different location than the apmMount
	if d.existsNoOpening(preload_go.UnixDomainSocketPath) {
		additionalEnvs = append(additionalEnvs, fmt.Sprintf("%s=%s", preload_go.UnixDomainSocketEnvVar, preload_go.UnixDomainSocketPath))
		injectMounts = append(injectMounts, unixDomainMount)
	} else {
		d.Logger.Debug("no unix domain socket at " + preload_go.UnixDomainSocketPath + " not mounting")
	}
	// add a mount & env var for the dsd socket if it exists
	// (won't exist for agent container or for a misconfigured agent)
	if d.existsNoOpening(preload_go.DogstatsDSocketPath) {
		additionalEnvs = append(additionalEnvs, fmt.Sprintf("%s=%s", preload_go.DogstatsDSocketEnvVar, preload_go.DogstatsDSocketPath))
		injectMounts = append(injectMounts, dsdMount)
	} else {
		d.Logger.Debug("no dsd socket at " + preload_go.DogstatsDSocketPath + " not mounting")
	}

	if !isAlpine {
		injectMounts = append(injectMounts, ldSoPreloadMount)
	}

	// need to create a mount for each potential config path on local disk.
	injectMounts = append(injectMounts, d.buildLocalDocMounts(props)...)
	additionalEnvs = append(additionalEnvs, []string{
		fmt.Sprintf("DD_CONFIG_SOURCES=%s", d.Cfg.ConfigSources),
		// make sure that the host injector labels this as docker, since it's in a container
		fmt.Sprintf("DD_INJECT_SENDER_TYPE=%s", telemetry.Docker),
		fmt.Sprintf("DD_APM_INSTRUMENTATION_DEBUG=%v", strings.EqualFold(d.Cfg.LogLevel, "debug")),
		fmt.Sprintf("DD_APM_INSTRUMENTATION_OUTPUT_PATHS=%s", strings.Join(d.Cfg.OutputPaths, ",")),
		// if we're not generating the service name on the image, don't generate it via the injector in the container
		fmt.Sprintf("DD_GENERATE_DD_SERVICE=%v", d.Cfg.GenerateDDService),
	}...)
	if isAlpine {
		hasLibGcc := findLibGcc(findFile)
		hasLibC := exists(findFile, "/usr/glibc-compat/lib/libc.so")

		var preloadLib string
		if hasLibC {
			// alpine distros with glibc-compat installed should have LD_PRELOAD set to launcher.preload.so
			// https://datadoghq.atlassian.net/browse/APMS-12035
			preloadLib = "launcher.preload.so"
		} else if hasLibGcc {
			preloadLib = "launcher.preload.so"
		} else {
			return ConfigUpdates{}, NoLibgccErr
		}
		additionalEnvs = append(additionalEnvs, fmt.Sprintf("LD_PRELOAD=%s/%s", preload_go.BinaryInstallPath, preloadLib))
	}

	additionalEnvs = append(additionalEnvs, maybeAddVars(props, envVars)...)

	// the context that auto_inject_runc runs in means it doesn't see the local machine's
	// env var, but it can read /etc/environment
	etcEnvVarContent := d.readEtcEnv()
	if etcEnvVarContent != "" {
		additionalEnvs = append(additionalEnvs, maybeAddOtherProductVars(etcEnvVarContent, envVars)...)
	}

	// add on the envVars since they weren't already included
	return ConfigUpdates{
		NewArgs:          args,
		AdditionalMounts: injectMounts,
		NewEnvs:          append(envVars, additionalEnvs...),
	}, nil
}

func (d DefaultConfigurator) buildLocalDocMounts(props preload_go.ConfigProps) []specs.Mount {
	var paths []string
	switch cr := d.ConfigReader.(type) {
	case interface {
		ConfigPath(props preload_go.ConfigProps) (string, error)
	}:
		path, err := cr.ConfigPath(props)
		if err != nil {
			d.Logger.Warn("unable to add additional paths", zap.Error(err))
			return nil
		}
		paths = []string{path}
	case interface {
		ConfigPaths(props preload_go.ConfigProps) ([]string, error)
	}:
		var err error
		paths, err = cr.ConfigPaths(props)
		if err != nil {
			d.Logger.Warn("unable to add additional paths", zap.Error(err))
			return nil
		}
	default:
		return nil
	}
	var out []specs.Mount
	for _, path := range paths {
		out = append(out, specs.Mount{
			Destination: path,
			Type:        "none",
			Source:      path,
			Options:     []string{"bind", "ro"},
		})
	}
	return out
}

func maybeAddVars(props preload_go.ConfigProps, vars []string) []string {
	var hasEnv, hasService, hasVersion bool
	for _, v := range vars {
		if strings.HasPrefix(v, "DD_ENV=") {
			hasEnv = true
		}
		if strings.HasPrefix(v, "DD_SERVICE=") {
			hasService = true
		}
		if strings.HasPrefix(v, "DD_VERSION=") {
			hasVersion = true
		}
	}
	var out []string
	if !hasEnv && props.Env != "" {
		out = append(out, "DD_ENV="+props.Env)
	}
	if !hasService && props.ServiceProps.DDName != "" && len(props.ServiceProps.Names) == 0 {
		out = append(out, "DD_SERVICE="+props.ServiceProps.DDName)
	}
	if !hasVersion && props.Version != "" {
		out = append(out, "DD_VERSION="+props.Version)
	}
	if props.ServiceNameGenerated {
		out = append(out, preload_go.BuildDDInjectionEnabled(props))
	}
	return out
}

func (d DefaultConfigurator) readEtcEnv() string {

	content, err := os.ReadFile("/etc/environment")
	if err != nil {
		d.Logger.Debug("Couldn't open /etc/environment", zap.Error(err))
		return ""
	}

	return string(content)
}

func maybeAddOtherProductVars(etcEnvVarContent string, vars []string) []string {

	allLines := strings.Split(string(etcEnvVarContent), "\n")

	var out []string
	for _, v := range allLines {
		if strings.HasPrefix(v, "DD_") {
			prodKey, _, found := strings.Cut(v, "=")

			if found {
				shouldAdd := true
				for _, v := range vars {
					if strings.HasPrefix(v, prodKey+"=") {
						shouldAdd = false
					}
				}

				if shouldAdd {
					out = append(out, v)
				}
			}
		}
	}

	return out
}
