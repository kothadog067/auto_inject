package docker

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opencontainers/runtime-spec/specs-go"
	"github.com/stretchr/testify/assert"

	"go.uber.org/zap"

	"github.com/datadog/preload_go"
)

func TestProcessor_Process(t *testing.T) {
	debRpmTmpDir := t.TempDir()
	ic := preload_go.InjectConfig{
		IgnoredArguments:   preload_go.IgnoredArguments{},
		Platform:           preload_go.PlatformDocker,
		ImmediateTelemetry: true,
		DebRpmPackagePath:  debRpmTmpDir,
	}
	// create directories for the libraries
	for _, lang := range []string{"java", "python", "ruby", "nodejs", "dotnet"} {
		_ = os.MkdirAll(filepath.Join(debRpmTmpDir, lang), 0755)
	}

	cfg := preload_go.GetConfig("")
	logger := zap.NewNop()
	cfg.LibraryConfig = preload_go.GetLegacyLibraryConfig(logger)
	p := Processor{
		Logger: logger,
		Configurator: DefaultConfigurator{
			Cfg:    cfg,
			Logger: logger,
			CLE:    preload_go.NewCommandLineEvaluator(logger, ic),
		},
	}
	data := []struct {
		name    string
		inSpec  specs.Spec
		outSpec specs.Spec
		err     error
	}{
		{
			name: "simple",
			inSpec: specs.Spec{
				Process: &specs.Process{
					Env:  []string{"FOO=BAR", "DD_API_KEY=asdf"},
					Args: []string{"java", "-jar", "Foo.jar"},
				},
				Root: &specs.Root{
					Path: "/home/test",
				},
				Mounts: []specs.Mount{
					{
						Destination: "/tmp/my_stuff",
						Type:        "none",
						Source:      "/tmp/my_stuff",
						Options:     []string{"bind", "ro"},
					},
				},
			},
			outSpec: specs.Spec{
				Process: &specs.Process{
					Env: []string{
						"FOO=BAR",
						"DD_API_KEY=asdf",
						"LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so",
						"DD_INJECT_SENDER_TYPE=docker",
						"DD_APM_INSTRUMENTATION_DEBUG=false",
						"DD_APM_INSTRUMENTATION_OUTPUT_PATHS=stderr",
						"DD_GENERATE_DD_SERVICE=true",
					},
					Args: []string{"java", "-jar", "Foo.jar"},
				},
				Root: &specs.Root{
					Path: "/home/test",
				},
				Mounts: []specs.Mount{
					{
						Destination: "/etc/ld.so.preload",
						Type:        "none",
						Source:      "/opt/datadog/apm/inject/ld.so.preload",
						Options:     []string{"bind", "ro"},
					},
					{
						Destination: debRpmTmpDir,
						Type:        "none",
						Source:      debRpmTmpDir,
						Options:     []string{"bind", "ro"},
					},
					{
						Destination: "/tmp/my_stuff",
						Type:        "none",
						Source:      "/tmp/my_stuff",
						Options:     []string{"bind", "ro"},
					},
				},
			},
		},
		{
			name: "not_found",
			inSpec: specs.Spec{
				Process: &specs.Process{
					Env: []string{
						"FOO=BAR",
						"DD_API_KEY=asdf",
					},
					Args: []string{"bloop", "do_thing"},
				},
				Root: &specs.Root{
					Path: "/home/test",
				},
				Mounts: []specs.Mount{
					{
						Destination: "/tmp/my_stuff",
						Type:        "none",
						Source:      "/tmp/my_stuff",
						Options:     []string{"bind", "ro"},
					},
				},
			},
			outSpec: specs.Spec{
				Process: &specs.Process{
					Env: []string{
						"FOO=BAR",
						"DD_API_KEY=asdf",
						"LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so",
						"DD_APM_INSTRUMENTATION_DEBUG=false",
						"DD_INJECT_SENDER_TYPE=docker",
						"DD_APM_INSTRUMENTATION_OUTPUT_PATHS=stderr",
						"DD_GENERATE_DD_SERVICE=true",
					},
					Args: []string{"bloop", "do_thing"},
				},
				Root: &specs.Root{
					Path: "/home/test",
				},
				Mounts: []specs.Mount{
					{
						Destination: "/tmp/my_stuff",
						Type:        "none",
						Source:      "/tmp/my_stuff",
						Options:     []string{"bind", "ro"},
					},
					{
						Destination: "/etc/ld.so.preload",
						Type:        "none",
						Source:      "/opt/datadog/apm/inject/ld.so.preload",
						Options:     []string{"bind", "ro"},
					},
					{
						Destination: debRpmTmpDir,
						Type:        "none",
						Source:      debRpmTmpDir,
						Options:     []string{"bind", "ro"},
					},
				},
			},
		},
		{
			name: "skip",
			inSpec: specs.Spec{
				Process: &specs.Process{
					Env:  []string{"DD_INSTRUMENT_SERVICE_WITH_APM=n", "FOO=BAR"},
					Args: []string{"java", "-jar", "Foo.jar"},
				},
				Root: &specs.Root{
					Path: "/home/test",
				},
				Mounts: []specs.Mount{
					{
						Destination: "/tmp/my_stuff",
						Type:        "none",
						Source:      "/tmp/my_stuff",
						Options:     []string{"bind", "ro"},
					},
				},
			},
			outSpec: specs.Spec{
				Process: &specs.Process{
					Env:  []string{"DD_INSTRUMENT_SERVICE_WITH_APM=n", "FOO=BAR"},
					Args: []string{"java", "-jar", "Foo.jar"},
				},
				Root: &specs.Root{
					Path: "/home/test",
				},
				Mounts: []specs.Mount{
					{
						Destination: "/tmp/my_stuff",
						Type:        "none",
						Source:      "/tmp/my_stuff",
						Options:     []string{"bind", "ro"},
					},
				},
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			spec, err := p.Process(context.Background(), d.inSpec)
			if !slices.Contains(d.inSpec.Process.Env, "DD_INSTRUMENT_SERVICE_WITH_APM=n") {
				apm2 := "/var/run/datadog/apm.socket"
				if _, err := os.Stat(apm2); err == nil {
					d.outSpec.Mounts = append(d.outSpec.Mounts, specs.Mount{
						Destination: "/var/run/datadog/apm.socket",
						Type:        "none",
						Source:      apm2,
						Options:     []string{"bind"}},
					)
				}

				dsd2 := "/var/run/datadog/dsd.socket"
				if _, err := os.Stat(dsd2); err == nil {
					d.outSpec.Mounts = append(d.outSpec.Mounts, specs.Mount{
						Destination: "/var/run/datadog/dsd.socket",
						Type:        "none",
						Source:      dsd2,
						Options:     []string{"bind"}},
					)
				}
			}

			assert.Equal(t, d.err, err)
			assert.ElementsMatch(t, d.outSpec.Process.Env, spec.Process.Env)
			assert.ElementsMatch(t, d.outSpec.Process.Args, spec.Process.Args)
			assert.Equal(t, d.outSpec.Root.Path, spec.Root.Path)
			assert.ElementsMatch(t, d.outSpec.Mounts, spec.Mounts)
		})
	}
}

func TestMergeEnvs(t *testing.T) {
	data := []struct {
		name       string
		processEnv []string
		newEnvs    []string
		outEnv     []string
	}{
		{
			name:       "simple",
			processEnv: []string{"FOO=BAR", "DD_TEST=asdf"},
			newEnvs:    []string{"DD_ENV=dev"},
			outEnv:     []string{"FOO=BAR", "DD_TEST=asdf", "DD_ENV=dev"},
		},
		{
			name:       "overwrite",
			processEnv: []string{"FOO=BAR", "LD_PRELOAD=asdf"},
			newEnvs:    []string{"DD_ENV=dev", "LD_PRELOAD=asdf:123"},
			outEnv:     []string{"FOO=BAR", "LD_PRELOAD=asdf:123", "DD_ENV=dev"},
		},
		{
			name:       "empty",
			processEnv: []string{"FOO=BAR", "LD_PRELOAD=asdf"},
			newEnvs:    nil,
			outEnv:     []string{"FOO=BAR", "LD_PRELOAD=asdf"},
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			outEnv := mergeEnvs(d.processEnv, d.newEnvs)
			assert.ElementsMatch(t, d.outEnv, outEnv)
		})
	}
}
