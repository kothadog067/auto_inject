package docker

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/opencontainers/runtime-spec/specs-go"
	"go.uber.org/zap"

	"github.com/datadog/preload_go"
)

var (
	dsdMount = specs.Mount{
		Destination: "/var/run/datadog/dsd.socket",
		Type:        "none",
		Source:      preload_go.DogstatsDSocketPath,
		Options:     []string{"bind"},
	}
	unixDomainMount = specs.Mount{
		Destination: "/var/run/datadog/apm.socket",
		Type:        "none",
		Source:      preload_go.UnixDomainSocketPath,
		Options:     []string{"bind"},
	}
	ldSoPreloadMount = specs.Mount{
		Destination: "/etc/ld.so.preload",
		Type:        "none",
		Source:      preload_go.BinaryInstallPath + "/ld.so.preload",
		Options:     []string{"bind", "ro"},
	}
)

type DefaultConfigurator struct {
	Cfg               preload_go.InjectionConfig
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
		FileName:          fileName,
		Args:              args,
		Envs:              envVars,
		FindFile:          findFile,
		ServiceNameSource: d.Cfg.ServiceNameSource,
	}
	props, err := d.ConfigPropsFinder.FindEnvAndService(pi)
	if err != nil {
		return ConfigUpdates{}, err
	}
	return d.addInjectionToContainer(d.CLE.IC, props, envVars)
}

// existsNoOpening uses os.Stat to check if a file exists.
func (d DefaultConfigurator) existsNoOpening(path string) bool {
	exists, err := existsNoOpening(path)
	if err != nil {
		if os.IsNotExist(err) {
			d.Logger.Debug(fmt.Sprintf("no path %s: mount skipped", path))
		} else {
			d.Logger.Debug("error checking for path", zap.Error(err))
		}
	}
	return exists
}

func existsNoOpening(path string) (bool, error) {
	_, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	return true, nil
}

func mkMount(path string) specs.Mount {
	return specs.Mount{
		Destination: path,
		Type:        "none",
		Source:      path,
		Options:     []string{"bind", "ro"},
	}
}

func (d DefaultConfigurator) addInjectionToContainer(ic preload_go.InjectConfig, props preload_go.ConfigProps, envVars []string) (ConfigUpdates, error) {
	injectMounts := []specs.Mount{}
	additionalEnvs := []string{}

	// As both musl and glibc can be present, the following injection is setup
	// - musl*, use the LD_PRELOAD environment variable to inject the preload library.
	// - glibc, use /etc/ld.so.preload, while LD_PRELOAD is enough to inject the first process and most childs, it's not guaranteed to be
	//  inherited by all child processes.
	injectMounts = append(injectMounts, ldSoPreloadMount)
	additionalEnvs = append(additionalEnvs, prepareLDPreloadVar(envVars))

	// TODO: these shouldn't be mounted here because they're mounted in addTracingToContainer
	// add a mount for the old deb and rpm paths if it exists
	if d.existsNoOpening(ic.DebRpmPackagePath) {
		injectMounts = append(injectMounts, mkMount(ic.DebRpmPackagePath))
	}

	// add a mount for the installer libraries if they exist
	if d.existsNoOpening(ic.InstallerPackagePath) {
		injectMounts = append(injectMounts, mkMount(ic.InstallerPackagePath))
	}

	// add a mount for the SSI remote config if it exists
	if d.existsNoOpening(preload_go.DatadogInstallerSSIConfigPath) {
		injectMounts = append(injectMounts, mkMount(preload_go.DatadogInstallerSSIConfigPath))
	}

	// add a mount & env var for the unix domain socket if it exists
	// as it may be in a different location than the apmMount
	if d.existsNoOpening(preload_go.UnixDomainSocketPath) {
		injectMounts = append(injectMounts, unixDomainMount)
	} else {
		d.Logger.Debug("no unix domain socket at " + preload_go.UnixDomainSocketPath + " not mounting")
	}
	// add a mount & env var for the dsd socket if it exists
	// (won't exist for agent container or for a misconfigured agent)
	if d.existsNoOpening(preload_go.DogstatsDSocketPath) {
		injectMounts = append(injectMounts, dsdMount)
	} else {
		d.Logger.Debug("no dsd socket at " + preload_go.DogstatsDSocketPath + " not mounting")
	}

	if d.existsNoOpening(preload_go.LegacyLibraryConfigPath) {
		injectMounts = append(injectMounts, mkMount(preload_go.LegacyLibraryConfigPath))
	}

	additionalEnvs = append(additionalEnvs, []string{
		// make sure that the host injector labels this as docker, since it's in a container
		fmt.Sprintf("DD_INJECT_SENDER_TYPE=%s", preload_go.PlatformDocker),
		fmt.Sprintf("DD_APM_INSTRUMENTATION_DEBUG=%v", strings.EqualFold(d.Cfg.LogLevel, "debug")),
		fmt.Sprintf("DD_APM_INSTRUMENTATION_OUTPUT_PATHS=%s", strings.Join(d.Cfg.OutputPaths, ",")),
		// if we're not generating the service name on the image, don't generate it via the injector in the container
		fmt.Sprintf("DD_GENERATE_DD_SERVICE=%v", d.Cfg.GenerateDDService),
	}...)

	additionalEnvs = append(additionalEnvs, maybeAddVars(props, envVars)...)

	// the context that auto_inject_runc runs in means it doesn't see the local machine's
	// env var, but it can read /etc/environment
	etcEnvVarContent := d.readEtcEnv()
	if etcEnvVarContent != "" {
		additionalEnvs = append(additionalEnvs, maybeAddOtherProductVars(etcEnvVarContent, envVars)...)
	}

	// add on the envVars since they weren't already included
	return ConfigUpdates{
		AdditionalMounts: injectMounts,
		NewEnvs:          additionalEnvs,
	}, nil
}

func getLDPreloadVar(vars []string) (string, bool) {
	for _, v := range vars {
		_, ldPreloadValue, found := strings.Cut(v, "LD_PRELOAD=")
		if found {
			return ldPreloadValue, true
		}
	}
	return "", false
}

func prepareLDPreloadVar(vars []string) string {
	launcherPath := filepath.Join(preload_go.BinaryInstallPath, "launcher.preload.so")
	ldPreloadVar, found := getLDPreloadVar(vars)
	if !found {
		return fmt.Sprintf("LD_PRELOAD=%s", launcherPath)
	}
	return fmt.Sprintf("LD_PRELOAD=%s", strings.Join([]string{ldPreloadVar, launcherPath}, ":"))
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
