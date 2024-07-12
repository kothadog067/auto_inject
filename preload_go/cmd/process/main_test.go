package main

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/datadog/preload_go/telemetry"

	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"

	"github.com/datadog/preload_go"

	"github.com/google/go-cmp/cmp"
)

type TestTelemetryClient struct {
}

func (tc TestTelemetryClient) Incr(telemetry.TelemetryInfo, string, float64, []string) {
}

func (tc TestTelemetryClient) Flush(context.Context) error {
	return nil
}

func Test_getConfig(t *testing.T) {
	data := []struct {
		name     string
		fileName string
		config   Config
	}{
		{
			name:     "everything",
			fileName: "testdata/all_fields.yaml",
			config: Config{
				LogLevel:          "debug",
				OutputPaths:       []string{"stderr"},
				Env:               "dev",
				GenerateDDService: true,
				ConfigSources:     "BASIC",
				IgnoredProcesses:  []string{"/**/myprocess", "**/myprocess", "/home/myuser/myprocess", "/home/myuser/*"},
				IgnoredArguments:  preload_go.IgnoredArguments{Java: []string{"-D1", "-D2"}, Node: []string{"-node1", "-node2"}, DotNet: []string{"-dotnet1", "-dotnet2"}, Python: []string{"-python1", "-python2"}, Ruby: []string{"-ruby1", "-ruby2"}},
				ServiceConfigs: []preload_go.NamedConfig{
					{
						Name: ".*foo.*",
						Config: preload_go.Config{
							Version:             1,
							Tracing:             preload_go.MakePointer(true),
							LogInjection:        preload_go.MakePointer(true),
							HealthMetrics:       preload_go.MakePointer(true),
							RuntimeMetrics:      preload_go.MakePointer(true),
							TracingSamplingRate: preload_go.MakePointer(1.0),
							TracingRateLimit:    preload_go.MakePointer(100),
						},
					},
					{
						Name: `/usr/local/bin/java.sh -jar bar.jar`,
						Config: preload_go.Config{
							Version:             1,
							Tracing:             preload_go.MakePointer(true),
							TracingSamplingRate: preload_go.MakePointer(0.2),
						},
					},
				},
			},
		},
		{
			name:     "bad_file",
			fileName: "testdata/bad_file.yaml",
			config:   getDefaultConfig(),
		},
		{
			name:     "no_file",
			fileName: "testdata/no_file.yaml", // file isn't there
			config:   getDefaultConfig(),
		},
		{
			name:     "minimal_file",
			fileName: "testdata/minimal_fields.yaml",
			config: Config{
				LogLevel:          "debug",
				OutputPaths:       []string{"stderr"},
				ConfigSources:     "BASIC",
				GenerateDDService: true,
			},
		},
		{
			name:     "bad_file_ignored_processes",
			fileName: "testdata/bad_file_ignored_processes.yaml",
			config:   getDefaultConfig(),
		},
		{
			name:     "bad_file_ignored_arguments",
			fileName: "testdata/bad_file_ignored_arguments.yaml",
			config: Config{
				LogLevel:          "debug",
				Env:               "dev1",
				OutputPaths:       []string{"stderr"},
				ConfigSources:     "BASIC",
				GenerateDDService: true,
			},
		},
		{
			name:     "bad_file_ignored_arguments_2",
			fileName: "testdata/bad_file_ignored_arguments_2.yaml",
			config: Config{
				LogLevel:          "debug",
				Env:               "dev1",
				OutputPaths:       []string{"stderr"},
				ConfigSources:     "BASIC",
				GenerateDDService: true,
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			cfg := getConfig(d.fileName)
			if diff := cmp.Diff(cfg, d.config); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_buildConfigReader(t *testing.T) {
	data := []struct {
		name   string
		envVar string
		cfg    Config
		cr     preload_go.ConfigReader
	}{
		{
			name:   "all_set",
			envVar: "LOCAL:/foo/bar",
			cfg: Config{
				ConfigSources:    "BASIC",
				IgnoredProcesses: []string{},
				ServiceConfigs: []preload_go.NamedConfig{
					{
						Name: ".*",
						Config: preload_go.Config{
							Version: 1,
						},
					},
				},
			},
			cr: preload_go.DocumentConfigReader{
				Path: "/foo/bar",
			},
		},
		{
			name:   "all_set_env_off",
			envVar: "OFF",
			cfg: Config{
				ConfigSources:    "BASIC",
				IgnoredProcesses: []string{},
				ServiceConfigs: []preload_go.NamedConfig{
					{
						Name: ".*",
						Config: preload_go.Config{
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
			cfg: Config{
				ConfigSources: "OFF",
			},
			cr: nil,
		},
		{
			name:   "cfg_cs_service_configs_set",
			envVar: "",
			cfg: Config{
				ConfigSources:    "LOCAL:/foo/bar",
				IgnoredProcesses: []string{},
				ServiceConfigs: []preload_go.NamedConfig{
					{
						Name: ".*",
						Config: preload_go.Config{
							Version: 1,
						},
					},
				},
			},
			cr: preload_go.MultiServiceConfigReader{
				ServiceConfigs: []preload_go.NamedConfig{
					{
						Name: ".*",
						Config: preload_go.Config{
							Version: 1,
						},
					},
				},
				Default: preload_go.DocumentConfigReader{
					Path: "/foo/bar",
				},
			},
		},
		{
			name:   "cfg_service_configs_set",
			envVar: "",
			cfg: Config{
				ServiceConfigs: []preload_go.NamedConfig{
					{
						Name: ".*",
						Config: preload_go.Config{
							Version: 1,
						},
					},
				},
			},
			cr: preload_go.MultiServiceConfigReader{
				ServiceConfigs: []preload_go.NamedConfig{
					{
						Name: ".*",
						Config: preload_go.Config{
							Version: 1,
						},
					},
				},
				Default: preload_go.DefaultConfigReader{},
			},
		},
		{
			name:   "nothing_set",
			envVar: "",
			cfg:    Config{},
			cr:     preload_go.DefaultConfigReader{},
		},
		{
			name:   "env_set",
			envVar: "BLOB:/foo/bar",
			cfg:    Config{},
			cr: preload_go.BucketConfigReader{
				Url: "/foo/bar",
			},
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

func Test_injectCmd(t *testing.T) {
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
			args: []string{"glibc:2.35", "/bin/ls2"},
			err:  nil,
		},
		{
			name: "ok libc path args",
			args: []string{"glibc:2.35", "/bin/ls2", "-lah", "/tmp"},
			err:  nil,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			tc := TestTelemetryClient{}
			err := injectCmd(context.Background(), d.args, d.env, Config{}, tc, zap.NewNop())
			assert.Equal(t, d.err, err)
		})
	}

}

func Test_writeFile(t *testing.T) {
	data := []struct {
		name        string
		outEnvp     []preload_go.EnvVar
		expectedOut string
	}{
		{
			name:        "all_fields",
			outEnvp:     []preload_go.EnvVar{{Key: "x", Value: "y"}, {Key: "r", Value: "w"}},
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
