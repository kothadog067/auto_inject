package docker

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/datadog/preload_go/telemetry"

	"github.com/opencontainers/runtime-spec/specs-go"
	"go.uber.org/zap"

	"github.com/datadog/preload_go"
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

	var additionalEnvs []string
	if !pir.Found {
		// if we don't find a known process name, mount the preload library and the tracer libraries and hope for the best.
		// alpine is special. It uses musl, which is a different libc implementation than other linux distros that use
		// glibc.
		// For musl, use the LD_PRELOAD environment variable to inject the preload library.
		// For glibc, use /etc/ld.so.preload.
		// The current version of the preload library should work for both.
		// check if this is alpine or not
		isAlpine := false
		alpineVersion, _ := findFile("/etc/alpine-release")
		if alpineVersion != nil {
			isAlpine = true
			alpineVersion.Close()
		}
		injectMounts := []specs.Mount{
			{
				Destination: preload_go.BaseApmPath,
				Type:        "none",
				Source:      preload_go.BaseApmPath,
				Options:     []string{"bind", "ro"},
			},
		}

		// add a mount for the installer path if it exists
		if _, err := os.Stat(preload_go.DatadogInstallerBase); err != nil {
			d.Logger.Debug("no installer path at " + preload_go.DatadogInstallerBase + " not mounting")
		} else {
			injectMounts = append(injectMounts, specs.Mount{
				Destination: preload_go.DatadogInstallerBase,
				Type:        "none",
				Source:      preload_go.DatadogInstallerBase,
				Options:     []string{"bind", "ro"},
			})
		}

		// add a mount & env var for the dsd socket if it exists
		// (won't exist for agent container or for a misconfigured agent)
		if _, err := os.Stat(preload_go.DogstatsDSocketPath); err != nil {
			d.Logger.Debug("no dsd socket at " + preload_go.DogstatsDSocketPath + " not mounting")
		} else {
			additionalEnvs = append(
				additionalEnvs,
				fmt.Sprintf("%s=%s",
					preload_go.DogstatsDSocketEnvVar,
					preload_go.DogstatsDSocketPath,
				),
			)
			injectMounts = append(injectMounts, specs.Mount{
				Destination: preload_go.DogstatsDSocketPath,
				Type:        "none",
				Source:      preload_go.DogstatsDSocketPath,
				Options:     []string{"bind"},
			},
			)
		}

		// add a mount & env var for the apm socket if it exists
		if _, err := os.Stat(preload_go.UnixDomainSocketPath); err != nil {
			d.Logger.Debug("no apm socket at " + preload_go.UnixDomainSocketPath + " not mounting")
		} else {
			additionalEnvs = append(
				additionalEnvs,
				fmt.Sprintf("%s=%s",
					preload_go.UnixDomainSocketEnvVar,
					preload_go.UnixDomainSocketPath,
				),
			)
			injectMounts = append(injectMounts, specs.Mount{
				Destination: preload_go.UnixDomainSocketPath,
				Type:        "none",
				Source:      preload_go.UnixDomainSocketPath,
				Options:     []string{"bind"},
			},
			)
		}

		if !isAlpine {
			injectMounts = append(injectMounts, specs.Mount{
				Destination: "/etc/ld.so.preload",
				Type:        "none",
				Source:      preload_go.BinaryInstallPath + "/ld.so.preload",
				Options:     []string{"bind", "ro"},
			})
		}
		// need to create a mount for each potential config path on local disk.
		injectMounts = append(injectMounts, d.buildLocalDocMounts(props)...)
		additionalEnvs = []string{
			fmt.Sprintf("DD_CONFIG_SOURCES=%s", d.Cfg.ConfigSources),
			// make sure that the host injector labels this as docker, since it's in a container
			fmt.Sprintf("DD_INJECT_SENDER_TYPE=%s", telemetry.Docker),
			fmt.Sprintf("DD_APM_INSTRUMENTATION_DEBUG=%v", strings.EqualFold(d.Cfg.LogLevel, "debug")),
			fmt.Sprintf("DD_APM_INSTRUMENTATION_OUTPUT_PATHS=%s", strings.Join(d.Cfg.OutputPaths, ",")),
			// if we're not generating the service name on the image, don't generate it via the injector in the container
			fmt.Sprintf("DD_GENERATE_DD_SERVICE=%v", d.Cfg.GenerateDDService),
		}
		if isAlpine {
			additionalEnvs = append(additionalEnvs, fmt.Sprintf("LD_PRELOAD=%s/musl-launcher.preload.so", preload_go.BinaryInstallPath))
		}
		additionalEnvs = append(additionalEnvs, maybeAddVars(props, envVars)...)
		// add on the envVars since they weren't already included
		additionalEnvs = append(additionalEnvs, envVars...)
		return ConfigUpdates{
			NewArgs:          args,
			AdditionalMounts: injectMounts,
			AdditionalEnvs:   additionalEnvs,
		}, nil
	}

	additionalEnvs = maybeAddVars(props, pir.Envs)

	// the context that auto_inject_runc runs in means it doesn't see the local machine's
	// env var, but it can read /etc/environment
	etcEnvVarContent := d.readEtcEnv()
	if etcEnvVarContent != "" {
		additionalEnvs = append(additionalEnvs, maybeAddOtherProductVars(etcEnvVarContent, envVars)...)
	}

	// if we instrument, then we don't need to mount the preload library, just the tracing libraries!
	updates := ConfigUpdates{
		NewArgs:        pir.Args,
		AdditionalEnvs: append(pir.Envs, additionalEnvs...),
		AdditionalMounts: []specs.Mount{
			{
				Destination: preload_go.BaseApmPath,
				Type:        "none",
				Source:      preload_go.BaseApmPath,
				Options:     []string{"bind", "ro"},
			},
		},
	}
	// add a mount for the installer path if it exists
	if _, err := os.Stat(preload_go.DatadogInstallerBase); err != nil {
		d.Logger.Debug("no installer path at " + preload_go.DatadogInstallerBase + " not mounting")
	} else {
		updates.AdditionalMounts = append(updates.AdditionalMounts, specs.Mount{
			Destination: preload_go.DatadogInstallerBase,
			Type:        "none",
			Source:      preload_go.DatadogInstallerBase,
			Options:     []string{"bind", "ro"},
		})
	}
	// add a mount & env var for the dsd socket if it exists
	// (won't exist for agent container or for a misconfigured agent)
	if _, err := os.Stat(preload_go.DogstatsDSocketPath); err != nil {
		d.Logger.Debug("no dsd socket at " + preload_go.DogstatsDSocketPath + " not mounting")
	} else {
		updates.AdditionalEnvs = append(
			updates.AdditionalEnvs,
			fmt.Sprintf("%s=%s",
				preload_go.DogstatsDSocketEnvVar,
				preload_go.DogstatsDSocketPath,
			),
		)
		updates.AdditionalMounts = append(updates.AdditionalMounts, specs.Mount{
			Destination: preload_go.DogstatsDSocketPath,
			Type:        "none",
			Source:      preload_go.DogstatsDSocketPath,
			Options:     []string{"bind"},
		},
		)
	}

	// add a mount & env var for the apm socket if it exists
	if _, err := os.Stat(preload_go.UnixDomainSocketPath); err != nil {
		d.Logger.Debug("no apm socket at " + preload_go.UnixDomainSocketPath + " not mounting")
	} else {
		updates.AdditionalEnvs = append(
			updates.AdditionalEnvs,
			fmt.Sprintf("%s=%s",
				preload_go.UnixDomainSocketEnvVar,
				preload_go.UnixDomainSocketPath,
			),
		)
		updates.AdditionalMounts = append(updates.AdditionalMounts, specs.Mount{
			Destination: preload_go.UnixDomainSocketPath,
			Type:        "none",
			Source:      preload_go.UnixDomainSocketPath,
			Options:     []string{"bind"},
		},
		)
	}
	return updates, nil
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
