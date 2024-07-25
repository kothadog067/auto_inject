package preload_go

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func Test_buildConfigReader(t *testing.T) {
	data := []struct {
		name   string
		envVar string
		cfg    InjectionConfig
		cr     ConfigReader
	}{
		{
			name:   "all_set",
			envVar: "LOCAL:/foo/bar",
			cfg: InjectionConfig{
				ConfigSources:    "BASIC",
				IgnoredProcesses: []string{},
				ServiceConfigs: []NamedConfig{
					{
						Name: ".*",
						Config: LibraryConfig{
							Version: 1,
						},
					},
				},
			},
			cr: DocumentConfigReader{
				Path: "/foo/bar",
			},
		},
		{
			name:   "all_set_env_off",
			envVar: "OFF",
			cfg: InjectionConfig{
				ConfigSources:    "BASIC",
				IgnoredProcesses: []string{},
				ServiceConfigs: []NamedConfig{
					{
						Name: ".*",
						Config: LibraryConfig{
							Version: 1,
						},
					},
				},
			},
			cr: nil,
		},
		{
			name:   "cfg_cs_set",
			envVar: "",
			cfg: InjectionConfig{
				ConfigSources: "OFF",
			},
			cr: nil,
		},
		{
			name:   "cfg_cs_service_configs_set",
			envVar: "",
			cfg: InjectionConfig{
				ConfigSources:    "LOCAL:/foo/bar",
				IgnoredProcesses: []string{},
				ServiceConfigs: []NamedConfig{
					{
						Name: ".*",
						Config: LibraryConfig{
							Version: 1,
						},
					},
				},
			},
			cr: MultiServiceConfigReader{
				ServiceConfigs: []NamedConfig{
					{
						Name: ".*",
						Config: LibraryConfig{
							Version: 1,
						},
					},
				},
				Default: DocumentConfigReader{
					Path: "/foo/bar",
				},
			},
		},
		{
			name:   "cfg_service_configs_set",
			envVar: "",
			cfg: InjectionConfig{
				ServiceConfigs: []NamedConfig{
					{
						Name: ".*",
						Config: LibraryConfig{
							Version: 1,
						},
					},
				},
			},
			cr: MultiServiceConfigReader{
				ServiceConfigs: []NamedConfig{
					{
						Name: ".*",
						Config: LibraryConfig{
							Version: 1,
						},
					},
				},
				Default: DefaultConfigReader{},
			},
		},
		{
			name:   "nothing_set",
			envVar: "",
			cfg:    InjectionConfig{},
			cr:     DefaultConfigReader{},
		},
	}
	logger := zap.NewNop()
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			cr := buildConfigReader(logger, d.cfg, d.envVar)
			if diff := cmp.Diff(cr, d.cr); diff != "" {
				t.Error(diff)
			}
		})
	}
}

/*
func Test_InjectCmdAgentURL(t *testing.T) {
	data := []struct {
		name               string
		envs               map[string]string
		expectedURL        string
		expectedSocketPath string
	}{
		{
			name: "DD_TRACE_AGENT_URL provided",
			envs: map[string]string{
				"DD_TRACE_AGENT_URL": "http://1.2.3.4:1234",
			},
			expectedURL: "http://1.2.3.4:1234/telemetry/proxy/api/v2/apmtelemetry",
		},
		{
			name: "DD_TRACE_AGENT_URL is a socket",
			envs: map[string]string{
				"DD_TRACE_AGENT_URL": "unix:///path/to/socket",
			},
			expectedURL:        "http://UDS__path_to_socket/telemetry/proxy/api/v2/apmtelemetry",
			expectedSocketPath: "/path/to/socket",
		},
		{
			name: "DD_TRACE_AGENT_URL provided",
			envs: map[string]string{
				"DD_TRACE_AGENT_URL": "http://1.2.3.4:1234",
			},
			expectedURL: "http://1.2.3.4:1234/telemetry/proxy/api/v2/apmtelemetry",
		},
		{
			name: "DD_AGENT_HOST set",
			envs: map[string]string{
				"DD_AGENT_HOST": "1.2.3.4",
			},
			expectedURL: "http://1.2.3.4:8126/telemetry/proxy/api/v2/apmtelemetry",
		},
		{
			name: "DD_AGENT_HOST and DD_TRACE_AGENT_PORT set",
			envs: map[string]string{
				"DD_AGENT_HOST":       "1.2.3.4",
				"DD_TRACE_AGENT_PORT": "1234",
			},
			expectedURL: "http://1.2.3.4:1234/telemetry/proxy/api/v2/apmtelemetry",
		},
		{
			name: "defaults (no socket)",
			envs: map[string]string{
				"DD_TRACE_AGENT_URL":  "",
				"DD_AGENT_HOST":       "",
				"DD_TRACE_AGENT_PORT": "",
			},
			expectedURL: "http://localhost:8126/telemetry/proxy/api/v2/apmtelemetry",
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			envs := map[string]*string{}
			for k := range d.envs {
				if val, ok := os.LookupEnv(k); ok {
					envs[k] = &val
				} else {
					envs[k] = nil
				}
			}

			t.Cleanup(func() {
				for k, v := range envs {
					if v == nil {
						os.Unsetenv(k)
					} else {
						os.Setenv(k, *v)
					}
				}
			})

			for k, v := range d.envs {
				os.Setenv(k, v)
			}

			var config *InjectConfig
			err := InjectCmd([]string{"glibc:2.35", "python"}, nil, InjectionConfig{},
				zap.NewNop(),
				WithInjectConfigHook(func(i *InjectConfig) { config = i }),
				WithCLEHook(func(cle *CommandLineEvaluator) { cle.MS.Client = &captureClient{} }),
			)
			if err == nil {
				t.Error("expected this to fail just setting this up for telemetry config")
			}

			if config == nil {
				t.Error("expected injection hook to run and set config")
			}

			telClientConfig := config.TelemetryClientConfig(zap.NewNop())
			if telClientConfig.URL != d.expectedURL {
				t.Errorf("expected telemetry url to be '%s' got '%s'",
					d.expectedURL,
					telClientConfig.URL)
			}

			if telClientConfig.UnixDomainSocketPath != d.expectedSocketPath {
				t.Errorf("expected socket to be '%s' got '%s'",
					d.expectedSocketPath,
					telClientConfig.UnixDomainSocketPath)
			}

		})
	}
}*/

func Test_InjectCmd(t *testing.T) {
	data := []struct {
		name     string
		args     []string
		env      []string
		expected []string
		err      error
	}{
		{
			name: "wrong zero args",
			args: []string{},
			err:  fmt.Errorf("invalid number of args, at least 2 args (libc, filename) are required; got 0"),
		},
		{
			name: "wrong one arg",
			args: []string{"/bin/ls"},
			err:  fmt.Errorf("invalid number of args, at least 2 args (libc, filename) are required; got 1"),
		},
		{
			name: "ok libc path",
			args: []string{"glibc:2.35", "/bin/ls"},
			err:  nil,
		},
		{
			name: "ok libc path args",
			args: []string{"glibc:2.35", "/bin/ls", "-lah", "/tmp"},
			err:  nil,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			err := InjectCmd(d.args, d.env, InjectionConfig{}, zap.NewNop())
			assert.Equal(t, d.err, err)
		})
	}

}

func Test_writeFile(t *testing.T) {
	data := []struct {
		name        string
		outEnvp     []EnvVar
		expectedOut string
	}{
		{
			name:        "all_fields",
			outEnvp:     []EnvVar{{Key: "x", Value: "y"}, {Key: "r", Value: "w"}},
			expectedOut: "\x81\xa4envs\x92\x82\xa1k\xc4\x01x\xa1v\xc4\x01y\x82\xa1k\xc4\x01r\xa1v\xc4\x01w",
		},
		{
			name:        "no_env",
			outEnvp:     nil,
			expectedOut: "\x81\xa4envs\x90",
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			r, w, _ := os.Pipe()
			writeProcessOutput(w, d.outEnvp)
			w.Close()

			var buf bytes.Buffer
			io.Copy(&buf, r)
			actual := buf.String()

			assert.Equal(t, d.expectedOut, actual)
		})
	}
}
