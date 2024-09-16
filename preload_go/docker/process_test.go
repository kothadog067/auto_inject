package docker

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opencontainers/runtime-spec/specs-go"
	"github.com/stretchr/testify/assert"

	"github.com/docker/docker/api/types"
	"github.com/google/go-cmp/cmp"
	"go.uber.org/zap"

	"github.com/datadog/preload_go"
)

type testConfigPropsFinder struct{}

func (t testConfigPropsFinder) FindEnvAndService(pi preload_go.ProcessInfo) (preload_go.ConfigProps, error) {
	return preload_go.ConfigProps{
		Env: "dev",
		ServiceProps: preload_go.ServiceProps{
			DDName:    "my-service",
			ConfigKey: "my-service",
		},
		Version: "1.0",
		ProcessProps: preload_go.ProcessProps{
			Path: "",
			Args: nil,
		},
		ContainerProps: preload_go.ContainerProps{
			Labels:    map[string]string{"the_label": "ABC"},
			Name:      "dockerhub/my-service",
			ShortName: "my-service",
			Tag:       "1.0",
		},
	}, nil
}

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
			Cfg:               cfg,
			Logger:            logger,
			CLE:               preload_go.NewCommandLineEvaluator(logger, ic),
			ConfigPropsFinder: testConfigPropsFinder{},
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
						"DD_SERVICE=my-service",
						"DD_ENV=dev",
						"DD_VERSION=1.0",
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
						"DD_ENV=dev",
						"LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so",
						"DD_APM_INSTRUMENTATION_DEBUG=false",
						"DD_INJECT_SENDER_TYPE=docker",
						"DD_APM_INSTRUMENTATION_OUTPUT_PATHS=stderr",
						"DD_SERVICE=my-service",
						"DD_VERSION=1.0",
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

func TestConfigPropsFinder_FindEnvAndService(t *testing.T) {
	logger := zap.NewNop()
	const (
		containerIDGood                = "ID123"
		containerIDNone                = "ID456"
		containerIDMulti               = "ID789"
		containerIDError               = "ERROR"
		containerIDPath                = "ID9876"
		containerIDLabeled             = "ID342"
		containerIDNoName              = "IDNONE"
		containerIDNoNameContainerName = "IDNONECONTAINERNAME"
	)
	data := []struct {
		name        string
		env         string
		containerID string
		pi          preload_go.ProcessInfo
		props       preload_go.ConfigProps
		errMsg      string
	}{
		{
			name:        "all_vals",
			env:         "ignore",
			containerID: containerIDGood,
			pi: preload_go.ProcessInfo{
				Envs: []string{
					"DD_ENV=dev",
					"DD_SERVICE=my_service",
					"DD_VERSION=1.0",
				},
			},
			props: preload_go.ConfigProps{
				Env: "dev",
				ServiceProps: preload_go.ServiceProps{
					DDName:    "my_service",
					ConfigKey: "my_service",
				},
				Version: "1.0",
				ContainerProps: preload_go.ContainerProps{
					Labels:    nil,
					Name:      "dd-agent:7",
					ShortName: "dd-agent",
					Tag:       "7",
				},
			},
			errMsg: "",
		},
		{
			name:        "no_env",
			env:         "ignore",
			containerID: containerIDGood,
			pi: preload_go.ProcessInfo{
				Envs: []string{
					"DD_SERVICE=my_service",
					"DD_VERSION=1.0",
				},
			},
			props: preload_go.ConfigProps{
				Env: "ignore",
				ServiceProps: preload_go.ServiceProps{
					DDName:    "my_service",
					ConfigKey: "my_service",
				},
				Version: "1.0",
				ContainerProps: preload_go.ContainerProps{
					Labels:    nil,
					Name:      "dd-agent:7",
					ShortName: "dd-agent",
					Tag:       "7",
				},
			},
			errMsg: "",
		},
		{
			name:        "path_check",
			env:         "prod",
			containerID: containerIDPath,
			pi:          preload_go.ProcessInfo{},
			props: preload_go.ConfigProps{
				Env: "prod",
				ServiceProps: preload_go.ServiceProps{
					DDName:    "secret-agent",
					ConfigKey: "secret-agent",
				},
				Version:              "",
				ServiceNameGenerated: true,
				ContainerProps: preload_go.ContainerProps{
					Labels:    nil,
					Name:      "repo.io/project/secret-agent:20",
					ShortName: "secret-agent",
					Tag:       "20",
				},
			},
			errMsg: "",
		},
		{
			name:        "no_service",
			env:         "ignore",
			containerID: containerIDGood,
			pi: preload_go.ProcessInfo{
				Envs: []string{
					"DD_ENV=dev",
				},
			},
			props: preload_go.ConfigProps{
				Env: "dev",
				ServiceProps: preload_go.ServiceProps{
					DDName:    "dd-agent",
					ConfigKey: "dd-agent",
				},
				Version:              "",
				ServiceNameGenerated: true,
				ContainerProps: preload_go.ContainerProps{
					Labels:    nil,
					Name:      "dd-agent:7",
					ShortName: "dd-agent",
					Tag:       "7",
				},
			},
			errMsg: "",
		},
		{
			name:        "error",
			env:         "ignore",
			containerID: containerIDError,
			pi: preload_go.ProcessInfo{
				Envs: []string{
					"DD_ENV=dev",
				},
			},
			props:  preload_go.ConfigProps{},
			errMsg: "error found",
		},
		{
			name:        "no_container",
			env:         "ignore",
			containerID: containerIDNone,
			pi: preload_go.ProcessInfo{
				Envs: []string{
					"DD_ENV=dev",
				},
			},
			props:  preload_go.ConfigProps{},
			errMsg: "no container found for id ID456",
		},
		{
			name:        "multi_container",
			env:         "ignore",
			containerID: containerIDMulti,
			pi: preload_go.ProcessInfo{
				Envs: []string{
					"DD_ENV=dev",
				},
			},
			props: preload_go.ConfigProps{
				Env: "dev",
				ServiceProps: preload_go.ServiceProps{
					DDName:    "dd-agent",
					ConfigKey: "dd-agent",
				},
				Version:              "",
				ServiceNameGenerated: true,
				ContainerProps: preload_go.ContainerProps{
					Labels:    nil,
					Name:      "dd-agent:7",
					ShortName: "dd-agent",
					Tag:       "7",
				},
			},
			errMsg: "",
		},
		{
			name:        "labels",
			env:         "ignore",
			containerID: containerIDLabeled,
			pi:          preload_go.ProcessInfo{},
			props: preload_go.ConfigProps{
				Env: "dev",
				ServiceProps: preload_go.ServiceProps{
					DDName:    "my-service",
					ConfigKey: "my-service",
				},
				Version: "1.1",
				ContainerProps: preload_go.ContainerProps{
					Labels: map[string]string{
						dockerLabelEnv:     "dev",
						dockerLabelVersion: "1.1",
						dockerLabelService: "my-service",
					},
					Name:      "repo.io/project/labeled-container:10",
					ShortName: "labeled-container",
					Tag:       "10",
				},
			},
			errMsg: "",
		},
		{
			name:        "blank_image_name",
			env:         "ignore",
			containerID: containerIDNoName,
			pi:          preload_go.ProcessInfo{},
			props: preload_go.ConfigProps{
				Env: "ignore",
			},
			errMsg: "",
		},
		{
			name:        "blank_image_name_container_name",
			env:         "ignore",
			containerID: containerIDNoNameContainerName,
			pi:          preload_go.ProcessInfo{},
			props: preload_go.ConfigProps{
				Env: "ignore",
				ServiceProps: preload_go.ServiceProps{
					DDName:    "container-name",
					ConfigKey: "container-name",
				},
				ServiceNameGenerated: true,
			},
			errMsg: "",
		},
	}
	containerLoader := func(ctx context.Context, containerID string, host string) ([]types.Container, error) {
		switch containerID {
		case containerIDGood:
			return []types.Container{
				{
					Image: "dd-agent:7",
				},
			}, nil
		case containerIDPath:
			return []types.Container{
				{
					Image: "repo.io/project/secret-agent:20",
				},
			}, nil
		case containerIDNoName:
			return []types.Container{
				{
					Image: "",
				},
			}, nil
		case containerIDNoNameContainerName:
			return []types.Container{
				{
					Image: "",
					Names: []string{"container-name"},
				},
			}, nil
		case containerIDLabeled:
			return []types.Container{
				{
					Image: "repo.io/project/labeled-container:10",
					Labels: map[string]string{
						dockerLabelEnv:     "dev",
						dockerLabelVersion: "1.1",
						dockerLabelService: "my-service",
					},
				},
			}, nil
		case containerIDNone:
			return nil, nil
		case containerIDMulti:
			return []types.Container{
				{
					Image: "dd-agent:7",
				},
				{
					Image: "java-tracer:1.5",
				},
			}, nil
		}
		return nil, errors.New("error found")
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			cpf := ConfigPropsFinder{
				Logger:            logger,
				ContainerID:       d.containerID,
				Env:               d.env,
				ContainerLoader:   containerLoader,
				GenerateDDService: true,
			}
			props, err := cpf.FindEnvAndService(d.pi)
			var errMsg string
			if err != nil {
				errMsg = err.Error()
			}
			if diff := cmp.Diff(props, d.props); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(errMsg, d.errMsg); diff != "" {
				t.Error(errMsg)
			}
		})
	}
}
