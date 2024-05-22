package main

import (
	"bytes"
	_ "embed"
	"io"
	"os"
	"testing"

	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"

	"github.com/datadog/preload_go"
	"github.com/datadog/preload_go/telemetry"

	"github.com/google/go-cmp/cmp"
)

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
				Platform: telemetry.Platform("host"),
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
				Platform:          telemetry.Platform("host"),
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
				Platform:          telemetry.Platform("host"),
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
				Platform:          telemetry.Platform("host"),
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

func Test_writeFile(t *testing.T) {
	data := []struct {
		name        string
		outFilename string
		outArgs     []string
		outEnvp     []string
		expectedOut string
	}{
		{
			name:        "all_fields",
			outFilename: "myfile1",
			outArgs:     []string{"a", "b", "c"},
			outEnvp:     []string{"x=y", "r=w"},
			expectedOut: "\x83\xa8fileName\xc4\amyfile1\xa4args\x93\xc4\x01a\xc4\x01b\xc4\x01c\xa4envs\x92\xc4\x03x=y\xc4\x03r=w",
		},
		{
			name:        "all_fields_multi_line_arg",
			outFilename: "myfile1",
			outArgs: []string{"a", "b", `multi
line`, "c"},
			outEnvp:     []string{"x=y", "r=w"},
			expectedOut: "\x83\xa8fileName\xc4\amyfile1\xa4args\x94\xc4\x01a\xc4\x01b\xc4\nmulti\nline\xc4\x01c\xa4envs\x92\xc4\x03x=y\xc4\x03r=w",
		},
		{
			name:        "no_args",
			outFilename: "myfile1",
			outArgs:     []string{},
			outEnvp:     []string{"x=y", "r=w"},
			expectedOut: "\x83\xa8fileName\xc4\amyfile1\xa4args\x90\xa4envs\x92\xc4\x03x=y\xc4\x03r=w",
		},
		{
			name:        "no_env",
			outFilename: "myfile1",
			outArgs:     []string{"a", "b", "c"},
			outEnvp:     []string{},
			expectedOut: "\x83\xa8fileName\xc4\amyfile1\xa4args\x93\xc4\x01a\xc4\x01b\xc4\x01c\xa4envs\x90",
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			r, w, _ := os.Pipe()
			writeProcessOutput(w, d.outFilename, d.outArgs, d.outEnvp)
			w.Close()

			var buf bytes.Buffer
			io.Copy(&buf, r)
			actual := buf.String()

			assert.Equal(t, d.expectedOut, actual)
		})
	}
}
