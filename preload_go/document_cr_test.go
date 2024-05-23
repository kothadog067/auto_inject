package preload_go

import (
	"context"
	_ "embed"
	"errors"
	"math/rand"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/zap"

	"github.com/datadog/preload_go/pointer"
)

func Test_yamlProcessor(t *testing.T) {
	data := []struct {
		name   string
		in     []byte
		out    Config
		errMsg string
	}{
		{
			name: "empty",
			in:   nil,
			out: Config{
				OverrideEnvVars: true,
			},
			errMsg: "",
		},
		{
			name: "all",
			in: []byte(
				`
{
	"version": 1,
	"service_language": "json",
	"tracing_enabled": true,
	"log_injection_enabled": true,
	"health_metrics_enabled": true,
	"runtime_metrics_enabled": true,
	"tracing_sampling_rate": 1.0,
	"tracing_rate_limit": 1,
	"tracing_tags": ["a=b", "foo"],
	"tracing_service_mapping": [
		{ "from_key": "mysql", "to_name": "super_db"},
		{ "from_key": "postgres", "to_name": "my_pg"}
	],
	"tracing_agent_timeout": 1,
	"tracing_header_tags": [
		{"header": "HEADER", "tag_name":"tag"}
	],
	"tracing_partial_flush_min_spans": 1,
	"tracing_debug": true,
	"tracing_log_level": "debug",
	"additional_environment_variables": [
		{"key":"FOO", "value":"BAR"}
	]
}
`),
			out: Config{
				OverrideEnvVars:     true,
				Version:             1,
				ServiceLanguage:     "json",
				Tracing:             pointer.Make(true),
				LogInjection:        pointer.Make(true),
				HealthMetrics:       pointer.Make(true),
				RuntimeMetrics:      pointer.Make(true),
				TracingSamplingRate: pointer.Make(1.0),
				TracingRateLimit:    pointer.Make(1),
				TracingTags:         []string{"a=b", "foo"},
				TracingServiceMapping: []TracingServiceMapEntry{
					{
						FromKey: "mysql",
						ToName:  "super_db",
					},
					{
						FromKey: "postgres",
						ToName:  "my_pg",
					},
				},
				TracingAgentTimeout: pointer.Make(1),
				TracingHeaderTags: []TracingHeaderTagEntry{
					{
						Header:  "HEADER",
						TagName: "tag",
					},
				},
				TracingPartialFlushMinSpans: pointer.Make(1),
				TracingDebug:                pointer.Make(true),
				TracingLogLevel:             pointer.Make("debug"),
				AdditionalEnvironmentVariables: []AdditionalEnvironmentVariable{
					{
						Key:   "FOO",
						Value: "BAR",
					},
				},
			},
			errMsg: "",
		},
		{
			name: "partial",
			in: []byte(
				`
{
	"version": 1,
	"service_language": "json",
	"tracing_enabled": true,
	"health_metrics_enabled": true,
	"runtime_metrics_enabled": true,
	"tracing_tags": ["a=b", "foo"],
	"tracing_service_mapping": [
		{ "from_key": "mysql", "to_name": "super_db"},
		{ "from_key": "postgres", "to_name": "my_pg"}
	],
	"tracing_agent_timeout": 1,
	"tracing_partial_flush_min_spans": 1,
	"tracing_debug": true,
	"additional_environment_variables": [
		{"key":"FOO", "value":"BAR"}
	]
}
`),
			out: Config{
				OverrideEnvVars: true,
				Version:         1,
				ServiceLanguage: "json",
				Tracing:         pointer.Make(true),
				HealthMetrics:   pointer.Make(true),
				RuntimeMetrics:  pointer.Make(true),
				TracingTags:     []string{"a=b", "foo"},
				TracingServiceMapping: []TracingServiceMapEntry{
					{
						FromKey: "mysql",
						ToName:  "super_db",
					},
					{
						FromKey: "postgres",
						ToName:  "my_pg",
					},
				},
				TracingAgentTimeout:         pointer.Make(1),
				TracingPartialFlushMinSpans: pointer.Make(1),
				TracingDebug:                pointer.Make(true),
				AdditionalEnvironmentVariables: []AdditionalEnvironmentVariable{
					{
						Key:   "FOO",
						Value: "BAR",
					},
				},
			},
			errMsg: "",
		},
		{
			name: "all_yaml",
			in: []byte(
				`
---
version: 1
service_language: json
tracing_enabled: true
log_injection_enabled: true
health_metrics_enabled: true
runtime_metrics_enabled: true
tracing_sampling_rate: 1.0
tracing_rate_limit: 1
tracing_tags: 
- a=b 
- foo
tracing_service_mapping:
- from_key: mysql
  to_name: super_db
- from_key: postgres
  to_name: my_pg
tracing_agent_timeout: 1
tracing_header_tags:
- header: HEADER
  tag_name: tag
tracing_partial_flush_min_spans: 1
tracing_debug: true
tracing_log_level: debug
additional_environment_variables:
- key: FOO
  value: BAR
`),
			out: Config{
				OverrideEnvVars:     true,
				Version:             1,
				ServiceLanguage:     "json",
				Tracing:             pointer.Make(true),
				LogInjection:        pointer.Make(true),
				HealthMetrics:       pointer.Make(true),
				RuntimeMetrics:      pointer.Make(true),
				TracingSamplingRate: pointer.Make(1.0),
				TracingRateLimit:    pointer.Make(1),
				TracingTags:         []string{"a=b", "foo"},
				TracingServiceMapping: []TracingServiceMapEntry{
					{
						FromKey: "mysql",
						ToName:  "super_db",
					},
					{
						FromKey: "postgres",
						ToName:  "my_pg",
					},
				},
				TracingAgentTimeout: pointer.Make(1),
				TracingHeaderTags: []TracingHeaderTagEntry{
					{
						Header:  "HEADER",
						TagName: "tag",
					},
				},
				TracingPartialFlushMinSpans: pointer.Make(1),
				TracingDebug:                pointer.Make(true),
				TracingLogLevel:             pointer.Make("debug"),
				AdditionalEnvironmentVariables: []AdditionalEnvironmentVariable{
					{
						Key:   "FOO",
						Value: "BAR",
					},
				},
			},
			errMsg: "",
		},
		{
			name: "partial_yaml",
			in: []byte(
				`
---
version: 1
service_language: json
tracing_enabled: true
health_metrics_enabled: true
runtime_metrics_enabled: true
tracing_tags: 
- a=b 
- foo
tracing_service_mapping:
- from_key: mysql
  to_name: super_db
- from_key: postgres
  to_name: my_pg
tracing_agent_timeout: 1
tracing_partial_flush_min_spans: 1
tracing_debug: true
additional_environment_variables:
- key: FOO
  value: BAR
`),
			out: Config{
				OverrideEnvVars: true,
				Version:         1,
				ServiceLanguage: "json",
				Tracing:         pointer.Make(true),
				HealthMetrics:   pointer.Make(true),
				RuntimeMetrics:  pointer.Make(true),
				TracingTags:     []string{"a=b", "foo"},
				TracingServiceMapping: []TracingServiceMapEntry{
					{
						FromKey: "mysql",
						ToName:  "super_db",
					},
					{
						FromKey: "postgres",
						ToName:  "my_pg",
					},
				},
				TracingAgentTimeout:         pointer.Make(1),
				TracingPartialFlushMinSpans: pointer.Make(1),
				TracingDebug:                pointer.Make(true),
				AdditionalEnvironmentVariables: []AdditionalEnvironmentVariable{
					{
						Key:   "FOO",
						Value: "BAR",
					},
				},
			},
			errMsg: "",
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			out, err := yamlProcessor(d.in)
			var errMsg string
			if err != nil {
				errMsg = err.Error()
			}
			if diff := cmp.Diff(out, d.out); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(errMsg, d.errMsg); diff != "" {
				t.Error(diff)
			}
		})
	}
}

//go:embed testdata/dd_config.yaml
var sampleContent string

func TestDocumentConfigReader_GetConfig(t *testing.T) {
	data := []struct {
		name   string
		path   string
		cfg    Config
		errMsg string
	}{
		{
			name:   "missing",
			path:   "testdata/missing",
			cfg:    Config{},
			errMsg: "file does not exist",
		},
		{
			name:   "missing_suffix",
			path:   "testdata/missing.json",
			cfg:    Config{},
			errMsg: "open testdata/missing.json: no such file or directory",
		},
		{
			name: "all.json",
			path: "testdata/all.json",
			cfg: Config{
				OverrideEnvVars:     true,
				Version:             1,
				ServiceLanguage:     "json",
				Tracing:             pointer.Make(true),
				LogInjection:        pointer.Make(true),
				HealthMetrics:       pointer.Make(true),
				RuntimeMetrics:      pointer.Make(true),
				TracingSamplingRate: pointer.Make(1.0),
				TracingRateLimit:    pointer.Make(1),
				TracingTags:         []string{"a=b", "foo"},
				TracingServiceMapping: []TracingServiceMapEntry{
					{
						FromKey: "mysql",
						ToName:  "super_db",
					},
					{
						FromKey: "postgres",
						ToName:  "my_pg",
					},
				},
				TracingAgentTimeout: pointer.Make(1),
				TracingHeaderTags: []TracingHeaderTagEntry{
					{
						Header:  "HEADER",
						TagName: "tag",
					},
				},
				TracingPartialFlushMinSpans: pointer.Make(1),
				TracingDebug:                pointer.Make(true),
				TracingLogLevel:             pointer.Make("debug"),
				AdditionalEnvironmentVariables: []AdditionalEnvironmentVariable{
					{
						Key:   "FOO",
						Value: "BAR",
					},
				},
			},
			errMsg: "",
		},
		{
			name: "default",
			path: "",
			cfg: Config{
				OverrideEnvVars: true,
				Version:         1,
				ServiceLanguage: "json",
				Tracing:         pointer.Make(true),
				HealthMetrics:   pointer.Make(true),
				RuntimeMetrics:  pointer.Make(true),
				TracingTags:     []string{"a=b", "foo"},
				TracingServiceMapping: []TracingServiceMapEntry{
					{
						FromKey: "mysql",
						ToName:  "super_db",
					},
					{
						FromKey: "postgres",
						ToName:  "my_pg",
					},
				},
				TracingAgentTimeout:         pointer.Make(1),
				TracingPartialFlushMinSpans: pointer.Make(1),
				TracingDebug:                pointer.Make(true),
				AdditionalEnvironmentVariables: []AdditionalEnvironmentVariable{
					{
						Key:   "FOO",
						Value: "BAR",
					},
				},
			},
			errMsg: "",
		},
	}
	// creating a default file for testing
	f, err := os.Create("dd_config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		os.Remove(f.Name())
	})
	f.WriteString(sampleContent)
	f.Close()
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			dcr := DocumentConfigReader{
				Path: d.path,
			}
			cfg, err := dcr.GetConfig(context.Background(), ConfigProps{})
			var errMsg string
			if err != nil {
				errMsg = err.Error()
			}
			if diff := cmp.Diff(cfg, d.cfg); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(errMsg, d.errMsg); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_readFileMissing(t *testing.T) {
	inData, err := readFile("/does/not/exist")
	if err == nil {
		t.Error("expected error, got none")
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Error("expected ErrNotExist, got:", err)
	}
	if inData != nil {
		t.Error("expected nil data, got:", inData)
	}
}

func TestLimitFileLength(t *testing.T) {
	// create temp file with junk in it
	tempDir := t.TempDir()
	tempFile, err := os.CreateTemp(tempDir, "big_file")
	if err != nil {
		t.Fatal(err)
	}
	//write out a file with 500K bytes
	data := make([]byte, 500_000)
	rand.Read(data)
	tempFile.Write(data)
	tempFile.Close()

	// read it back, make sure it's identical and only maxFileSize
	inData, err := readFile(tempFile.Name())
	if err != nil {
		t.Fatal(err)
	}
	if len(inData) != maxFileSize {
		t.Error("expected ", maxFileSize, " bytes only, got: ", len(inData))
	}
	if diff := cmp.Diff(data[:maxFileSize], inData); diff != "" {
		t.Error(diff)
	}
}

type ConfigReaderTester struct {
	Config Config
	Err    error
}

func (crt ConfigReaderTester) GetConfig(_ context.Context, _ ConfigProps) (Config, error) {
	return crt.Config, crt.Err
}

func TestMultiConfigReader_ConfigPaths(t *testing.T) {
	mcr := MultiConfigReader{CRs: []ConfigReader{
		BucketConfigReader{Url: "s3://my_bucket"},
		DefaultConfigReader{},
		DocumentConfigReader{Path: "/etc/ddog/config.yaml"},
		DefaultConfigReader{},
		DocumentConfigReader{Path: "/etc/ddoc/configs/{env}/{service}-{version}.yml"},
	}}
	expected := []string{
		"/etc/ddog/config.yaml",
		"/etc/ddoc/configs/dev/dd-agent-7.yml",
	}
	paths, err := mcr.ConfigPaths(ConfigProps{
		Env:          "dev",
		ServiceProps: ServiceProps{ConfigKey: "dd-agent"},
		Version:      "7",
	})
	if err != nil {
		t.Error(err)
	}
	if diff := cmp.Diff(paths, expected); diff != "" {
		t.Error(diff)
	}
}

func TestMultiConfigReader_GetConfig(t *testing.T) {
	data := []struct {
		name    string
		configs []ConfigReader
		output  Config
		errMsg  string
	}{
		{
			name: "first_works",
			configs: []ConfigReader{
				ConfigReaderTester{
					Config: Config{Version: 1},
					Err:    nil,
				},
				ConfigReaderTester{
					Config: Config{},
					Err:    errors.New("nope"),
				},
			},
			output: Config{Version: 1},
			errMsg: "",
		},
		{
			name: "second_works",
			configs: []ConfigReader{
				ConfigReaderTester{
					Config: Config{},
					Err:    errors.New("nope"),
				},
				ConfigReaderTester{
					Config: Config{Version: 1},
					Err:    nil,
				},
			},
			output: Config{Version: 1},
			errMsg: "",
		},
		{
			name: "neither_works",
			configs: []ConfigReader{
				ConfigReaderTester{
					Config: Config{},
					Err:    errors.New("nope"),
				},
				ConfigReaderTester{
					Config: Config{},
					Err:    errors.New("nope2"),
				},
			},
			output: Config{},
			errMsg: "nope\nnope2\nno valid config",
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			mcr := MultiConfigReader{CRs: d.configs}
			config, err := mcr.GetConfig(context.Background(), ConfigProps{})
			var errMsg string
			if err != nil {
				errMsg = err.Error()
			}
			if diff := cmp.Diff(config, d.output); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(errMsg, d.errMsg); diff != "" {
				t.Error(diff)
			}
		})
	}

}

func TestBuildConfigReader(t *testing.T) {
	data := []struct {
		name string
		in   string
		out  ConfigReader
	}{
		{"off", "OFF", nil},
		{"empty", "", nil},
		{"unknown", "WRONG!", nil},
		{"remote", "REMOTE", nil},
		{"basic", "BASIC", DefaultConfigReader{}},
		{"s3", "BLOB:https://server/path", BucketConfigReader{Url: "https://server/path"}},
		{"local", "LOCAL:/tmp/file.yaml", DocumentConfigReader{Path: "/tmp/file.yaml"}},
		{"multi_invalid", "REMOTE;POTATO;OFF", nil},
		{"multi", "REMOTE;BLOB:https://server/path;LOCAL:/tmp/file.yaml;POTATO;BASIC;OFF",
			MultiConfigReader{
				CRs: []ConfigReader{
					BucketConfigReader{Url: "https://server/path"},
					DocumentConfigReader{Path: "/tmp/file.yaml"},
					DefaultConfigReader{},
				},
			},
		},
	}
	logger := zap.NewNop()
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			cr := BuildConfigReader(logger, d.in)
			if diff := cmp.Diff(cr, d.out); diff != "" {
				t.Error(diff)
			}
		})
	}
}
