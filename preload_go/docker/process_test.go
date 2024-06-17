package docker

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/opencontainers/runtime-spec/specs-go"

	"github.com/datadog/preload_go/telemetry"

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

type TestJava struct {
	preload_go.Java
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (TestJava) InstallationLocation() string {
	return "/"
}

func TestProcessor_Process(t *testing.T) {
	p := Processor{
		Logger: zap.NewNop(),
		Configurator: DefaultConfigurator{
			Cfg:          GetDefaultConfig(),
			ConfigReader: preload_go.DefaultConfigReader{},
			Logger:       zap.NewNop(),
			CLE: preload_go.CommandLineEvaluator{
				Logger: zap.NewNop(),
				Languages: map[string]preload_go.LangProcessor{
					"java": TestJava{
						Java: preload_go.Java{
							Logger: zap.NewNop(),
						},
					},
				},
				InstallationLocations: map[string]string{
					"java": "/",
				},
				MS: telemetry.MetricSender{
					Client: telemetry.NewClient(telemetry.ClientConfig{URL: "foo", UnixDomainSocketPath: preload_go.UnixDomainSocketPath}, zap.NewNop()),
				},
				Platform:     telemetry.Docker,
				Alternatives: nil,
			},
			ConfigPropsFinder: testConfigPropsFinder{},
		},
	}
	data := []struct {
		name    string
		inSpec  specs.Spec
		outSpec specs.Spec
		errMsg  string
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
						"DD_TRACE_AGENT_URL=unix:///opt/datadog/apm/inject/run/apm.socket",
						"DD_TRACE_ENABLED=true",
						"DD_LOGS_INJECTION=true",
						"DD_SERVICE=my-service",
						"DD_ENV=dev",
						"DD_TRACE_HEALTH_METRICS_ENABLED=true",
						"DD_VERSION=1.0",
						"DD_TAGS=_dd.injection.mode:docker",
						"DD_INJECTION_ENABLED=tracer",
						"DD_TELEMETRY_FORWARDER_PATH=" + os.Args[0],
						"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
					},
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
					{
						Destination: "/opt/datadog/apm",
						Type:        "none",
						Source:      "/opt/datadog/apm",
						Options:     []string{"bind", "ro"},
					},
				},
			},
			errMsg: "",
		},
		{
			name: "not_found",
			inSpec: specs.Spec{
				Process: &specs.Process{
					Env:  []string{"FOO=BAR", "DD_API_KEY=asdf"},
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
						"DD_CONFIG_SOURCES=BASIC",
						"DD_ENV=dev",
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
						Destination: "/opt/datadog/apm",
						Type:        "none",
						Source:      "/opt/datadog/apm",
						Options:     []string{"bind", "ro"},
					},
					{
						Destination: "/etc/ld.so.preload",
						Type:        "none",
						Source:      "/opt/datadog/apm/inject/ld.so.preload",
						Options:     []string{"bind", "ro"},
					},
				},
			},
			errMsg: "",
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
			errMsg: "",
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			spec, err := p.Process(context.Background(), d.inSpec)
			var errMsg string
			if err != nil {
				errMsg = err.Error()
			}
			//remove DD_DOGSTATSD_SOCKET if it's in the env slice
			spec.Process.Env = slices.DeleteFunc(spec.Process.Env, func(s string) bool {
				return strings.HasPrefix(s, "DD_DOGSTATSD_SOCKET=")
			})
			//remove DD_APM_RECEIVER_SOCKET if it's in the env slice
			spec.Process.Env = slices.DeleteFunc(spec.Process.Env, func(s string) bool {
				return strings.HasPrefix(s, "DD_APM_RECEIVER_SOCKET=")
			})
			if diff := cmp.Diff(spec.Process.Env, d.outSpec.Process.Env, cmpopts.SortSlices(func(x, y string) bool { return x < y })); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(spec.Process.Args, d.outSpec.Process.Args); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(spec.Root.Path, d.outSpec.Root.Path); diff != "" {
				t.Error(diff)
			}

			// if the dogstatsd socket is on this machine, skip it in the list of mounts
			outSpecPos := 0
			for _, v := range spec.Mounts {
				if v.Destination == preload_go.DogstatsDSocketPath {
					continue
				}
				if v.Destination == preload_go.DatadogInstallerBase {
					continue
				}
				if v.Destination == filepath.Join(preload_go.BinaryInstallPath, "/run/apm.socket") {
					continue
				}
				if d.outSpec.Mounts[outSpecPos].Destination != v.Destination ||
					d.outSpec.Mounts[outSpecPos].Type != v.Type ||
					d.outSpec.Mounts[outSpecPos].Source != v.Source ||
					!slices.Equal(d.outSpec.Mounts[outSpecPos].Options, v.Options) {
					t.Errorf("mounts not equal\nexpected: %+v\nactual: %+v", d.outSpec.Mounts, spec.Mounts)
				}
				outSpecPos++
			}

			if diff := cmp.Diff(errMsg, d.errMsg); diff != "" {
				t.Error(diff)
			}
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
