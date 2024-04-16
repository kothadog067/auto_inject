package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/datadog/preload_go"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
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

func Test_writeFile(t *testing.T) {
	data := []struct {
		name        string
		guid        string
		outFilename string
		outArgs     []string
		outEnvp     []string
	}{
		{
			name:        "all_fields",
			guid:        genGuid(t),
			outFilename: "myfile1",
			outArgs:     []string{"a", "b", "c"},
			outEnvp:     []string{"x=y", "r=w"},
		},
		{
			name:        "all_fields_multi_line_arg",
			guid:        genGuid(t),
			outFilename: "myfile1",
			outArgs: []string{"a", "b", `multi

line`, "c"},
			outEnvp: []string{"x=y", "r=w"},
		},
		{
			name:        "no_args",
			guid:        genGuid(t),
			outFilename: "myfile1",
			outArgs:     []string{},
			outEnvp:     []string{"x=y", "r=w"},
		},
		{
			name:        "no_env",
			guid:        genGuid(t),
			outFilename: "myfile1",
			outArgs:     []string{"a", "b", "c"},
			outEnvp:     []string{},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			writeFile(d.guid, d.outFilename, d.outArgs, d.outEnvp)
			expected := buildExpected(d.outFilename, d.outArgs, d.outEnvp)
			actual, err := os.ReadFile("/tmp/dd_process_info_" + d.guid)
			if err != nil {
				t.Fatal("file not written", err)
			}
			if diff := cmp.Diff(expected, string(actual)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func buildExpected(outFilename string, outArgs []string, outEnvp []string) string {
	const sep = "\n\a\n"
	expected := strings.Join(
		[]string{
			outFilename,
			strconv.Itoa(len(outArgs)),
		}, sep)
	if len(outArgs) > 0 {
		expected = strings.Join([]string{expected, strings.Join(outArgs, sep)}, sep)
	}
	expected = strings.Join([]string{expected, strconv.Itoa(len(outEnvp))}, sep)
	if len(outEnvp) > 0 {
		expected = strings.Join([]string{expected, strings.Join(outEnvp, sep)}, sep)
	}
	expected = expected + sep
	return expected
}

func Test_configureLogger(t *testing.T) {
	{
		d := t.TempDir()

		testLog := d + string(filepath.Separator) + "test.log"
		l, err := configureLogger(Config{
			LogLevel:    "debug",
			OutputPaths: []string{testLog},
		})
		if err != nil {
			t.Fatal(err)
		}
		// try to write a log
		l.Debug("message")
		// try to read from the file
		b, err := os.ReadFile(testLog)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println(string(b))
		var check struct {
			Level string `json:"level"`
			Msg   string `json:"msg"`
		}
		err = json.Unmarshal(b, &check)
		if err != nil {
			t.Fatal(err)
		}
		if check.Level != "debug" || check.Msg != "message" {
			t.Error("unexpected values", check)
		}
	}
	// now to create a 2nd directory that we don't have permission to
	{
		d := t.TempDir()
		fmt.Println(d)

		testLog := d + string(filepath.Separator) + "test.log"

		err := os.Chmod(d, 0000)
		if err != nil {
			t.Fatal(err)
		}
		_, err = configureLogger(Config{
			LogLevel:    "debug",
			OutputPaths: []string{testLog},
		})
		if err == nil {
			t.Fatal("expected an error, got nothing")
		}
	}
}

func genGuid(t *testing.T) string {
	guid := uuid.NewString()
	t.Cleanup(func() {
		os.Remove("/tmp/dd_process_info_" + guid)
	})
	return guid
}
