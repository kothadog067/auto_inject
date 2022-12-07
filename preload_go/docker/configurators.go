package docker

import (
	"context"
	"fmt"
	"strings"

	"github.com/datadog/preload_go"
	"github.com/opencontainers/runtime-spec/specs-go"
	"go.uber.org/zap"
)

type ConfiguratorFunc func(context.Context, []string, []string) (ConfigUpdates, error)

func (cf ConfiguratorFunc) Config(ctx context.Context, args []string, envVars []string) (ConfigUpdates, error) {
	return cf(ctx, args, envVars)
}

// Preload does nothing other than mount the injection volumes to let preloading work
func Preload(args []string) (ConfigUpdates, error) {
	// just add mounts
	// - /opt/datadog/inject/ld.so.preload:/etc/ld.so.preload:ro
	// - /opt/datadog:/opt/datadog:ro
	return ConfigUpdates{
		NewArgs:        args,
		AdditionalEnvs: nil,
		AdditionalMounts: []specs.Mount{
			{
				Destination: "/etc/ld.so.preload",
				Type:        "none",
				Source:      "/opt/datadog/inject/ld.so.preload",
				Options:     []string{"bind", "ro"},
			},
			{
				Destination: "/opt/datadog",
				Type:        "none",
				Source:      "/opt/datadog",
				Options:     []string{"bind", "ro"},
			},
		},
	}, nil
}

type DefaultConfigurator struct {
	Cfg    Config
	CR     preload_go.ConfigReader
	Logger *zap.Logger
}

func (d DefaultConfigurator) Config(ctx context.Context, args []string, envVars []string) (ConfigUpdates, error) {
	d.Logger.Debug("Args passed in to Placeholder", zap.Strings("args", args))
	pi := preload_go.ProcessInfo{
		FileName: "",
		Args:     args,
		Envs:     envVars,
	}
	env, service, err := preload_go.FindEnvAndService(d.Logger, pi)
	if err != nil {
		return ConfigUpdates{}, err
	}

	pir, err := preload_go.Process(ctx, env, service, pi, d.CR, d.Logger)
	if err != nil {
		return ConfigUpdates{}, err
	}

	if !pir.Found {
		// if we don't find a known process name, mount the preload library and the tracer libraries and hope for the best.
		return ConfigUpdates{
			NewArgs: args,
			AdditionalMounts: []specs.Mount{
				{
					Destination: "/etc/ld.so.preload",
					Type:        "none",
					Source:      "/opt/datadog/inject/ld.so.preload",
					Options:     []string{"bind", "ro"},
				},
				{
					Destination: "/opt/datadog",
					Type:        "none",
					Source:      "/opt/datadog",
					Options:     []string{"bind", "ro"},
				},
			},
			AdditionalEnvs: []string{
				fmt.Sprintf("DD_CONFIG_SOURCES=%s", d.Cfg.ConfigSources),
				fmt.Sprintf("DD_INJECT_DEBUG=%v", strings.EqualFold(d.Cfg.LogLevel, "debug")),
				fmt.Sprintf("DD_OUTPUT_PATHS=%s", strings.Join(d.Cfg.OutputPaths, ",")),
			},
		}, nil
	}

	// if we instrument, then we don't need to mount the preload library, just the tracing libraries!
	return ConfigUpdates{
		NewArgs:        pir.Args,
		AdditionalEnvs: pir.Envs,
		AdditionalMounts: []specs.Mount{
			{
				Destination: "/opt/datadog",
				Type:        "none",
				Source:      "/opt/datadog",
				Options:     []string{"bind", "ro"},
			},
		},
	}, nil
}

func DoNothing(logger *zap.Logger, args []string) (ConfigUpdates, error) {
	logger.Debug("Args passed in to DoNothing", zap.Strings("args", args))

	return ConfigUpdates{
		NewArgs:          args,
		AdditionalEnvs:   nil,
		AdditionalMounts: nil,
	}, nil
}
