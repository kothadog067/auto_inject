package preload_go

import (
	"context"
	_ "embed"
	"errors"
	"math/rand"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func Test_yamlProcessor(t *testing.T) {
	data := []struct {
		name   string
		in     []byte
		out    LibraryConfig
		errMsg string
	}{
		{
			name: "empty",
			in:   nil,
			out: LibraryConfig{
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
			out: LibraryConfig{
				OverrideEnvVars:     true,
				Version:             1,
				Tracing:             MakePointer(true),
				LogInjection:        MakePointer(true),
				HealthMetrics:       MakePointer(true),
				RuntimeMetrics:      MakePointer(true),
				TracingSamplingRate: MakePointer(1.0),
				TracingRateLimit:    MakePointer(1),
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
				TracingAgentTimeout: MakePointer(1),
				TracingHeaderTags: []TracingHeaderTagEntry{
					{
						Header:  "HEADER",
						TagName: "tag",
					},
				},
				TracingPartialFlushMinSpans: MakePointer(1),
				TracingDebug:                MakePointer(true),
				TracingLogLevel:             MakePointer("debug"),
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
			out: LibraryConfig{
				OverrideEnvVars: true,
				Version:         1,
				Tracing:         MakePointer(true),
				HealthMetrics:   MakePointer(true),
				RuntimeMetrics:  MakePointer(true),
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
				TracingAgentTimeout:         MakePointer(1),
				TracingPartialFlushMinSpans: MakePointer(1),
				TracingDebug:                MakePointer(true),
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
			out: LibraryConfig{
				OverrideEnvVars:     true,
				Version:             1,
				Tracing:             MakePointer(true),
				LogInjection:        MakePointer(true),
				HealthMetrics:       MakePointer(true),
				RuntimeMetrics:      MakePointer(true),
				TracingSamplingRate: MakePointer(1.0),
				TracingRateLimit:    MakePointer(1),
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
				TracingAgentTimeout: MakePointer(1),
				TracingHeaderTags: []TracingHeaderTagEntry{
					{
						Header:  "HEADER",
						TagName: "tag",
					},
				},
				TracingPartialFlushMinSpans: MakePointer(1),
				TracingDebug:                MakePointer(true),
				TracingLogLevel:             MakePointer("debug"),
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
			out: LibraryConfig{
				OverrideEnvVars: true,
				Version:         1,
				Tracing:         MakePointer(true),
				HealthMetrics:   MakePointer(true),
				RuntimeMetrics:  MakePointer(true),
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
				TracingAgentTimeout:         MakePointer(1),
				TracingPartialFlushMinSpans: MakePointer(1),
				TracingDebug:                MakePointer(true),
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
		cfg    LibraryConfig
		errMsg string
	}{
		{
			name:   "missing",
			path:   "testdata/missing",
			cfg:    LibraryConfig{},
			errMsg: "file does not exist",
		},
		{
			name:   "missing_suffix",
			path:   "testdata/missing.json",
			cfg:    LibraryConfig{},
			errMsg: "open testdata/missing.json: no such file or directory",
		},
		{
			name: "all.json",
			path: "testdata/all.json",
			cfg: LibraryConfig{
				OverrideEnvVars:     true,
				Version:             1,
				Tracing:             MakePointer(true),
				LogInjection:        MakePointer(true),
				HealthMetrics:       MakePointer(true),
				RuntimeMetrics:      MakePointer(true),
				TracingSamplingRate: MakePointer(1.0),
				TracingRateLimit:    MakePointer(1),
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
				TracingAgentTimeout: MakePointer(1),
				TracingHeaderTags: []TracingHeaderTagEntry{
					{
						Header:  "HEADER",
						TagName: "tag",
					},
				},
				TracingPartialFlushMinSpans: MakePointer(1),
				TracingDebug:                MakePointer(true),
				TracingLogLevel:             MakePointer("debug"),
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
			cfg: LibraryConfig{
				OverrideEnvVars: true,
				Version:         1,
				Tracing:         MakePointer(true),
				HealthMetrics:   MakePointer(true),
				RuntimeMetrics:  MakePointer(true),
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
				TracingAgentTimeout:         MakePointer(1),
				TracingPartialFlushMinSpans: MakePointer(1),
				TracingDebug:                MakePointer(true),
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
