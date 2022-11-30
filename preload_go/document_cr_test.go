package preload_go

import (
	"context"
	"errors"
	"github.com/google/go-cmp/cmp"
	"math/rand"
	"os"
	"testing"
)

func Test_yamlProcessor(t *testing.T) {
	data := []struct {
		name   string
		in     []byte
		out    Config
		errMsg string
	}{
		{
			name:   "empty",
			in:     nil,
			out:    Config{},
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
				Version:             1,
				ServiceLanguage:     "json",
				Tracing:             boolP(true),
				LogInjection:        boolP(true),
				HealthMetrics:       boolP(true),
				RuntimeMetrics:      boolP(true),
				TracingSamplingRate: floatp(1.0),
				TracingRateLimit:    intP(1),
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
				TracingAgentTimeout: intP(1),
				TracingHeaderTags: []TracingHeaderTagEntry{
					{
						Header:  "HEADER",
						TagName: "tag",
					},
				},
				TracingPartialFlushMinSpans: intP(1),
				TracingDebug:                boolP(true),
				TracingLogLevel:             stringP("debug"),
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
				Version:         1,
				ServiceLanguage: "json",
				Tracing:         boolP(true),
				HealthMetrics:   boolP(true),
				RuntimeMetrics:  boolP(true),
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
				TracingAgentTimeout:         intP(1),
				TracingPartialFlushMinSpans: intP(1),
				TracingDebug:                boolP(true),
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
				Version:             1,
				ServiceLanguage:     "json",
				Tracing:             boolP(true),
				LogInjection:        boolP(true),
				HealthMetrics:       boolP(true),
				RuntimeMetrics:      boolP(true),
				TracingSamplingRate: floatp(1.0),
				TracingRateLimit:    intP(1),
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
				TracingAgentTimeout: intP(1),
				TracingHeaderTags: []TracingHeaderTagEntry{
					{
						Header:  "HEADER",
						TagName: "tag",
					},
				},
				TracingPartialFlushMinSpans: intP(1),
				TracingDebug:                boolP(true),
				TracingLogLevel:             stringP("debug"),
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
				Version:         1,
				ServiceLanguage: "json",
				Tracing:         boolP(true),
				HealthMetrics:   boolP(true),
				RuntimeMetrics:  boolP(true),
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
				TracingAgentTimeout:         intP(1),
				TracingPartialFlushMinSpans: intP(1),
				TracingDebug:                boolP(true),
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

func TestDocumentConfigReader_GetConfig(t *testing.T) {
	data := []struct {
		name     string
		dir      string
		filename string
		cfg      Config
		errMsg   string
	}{
		{
			name:     "missing",
			dir:      "testdata",
			filename: "missing",
			cfg:      Config{},
			errMsg:   "file does not exist",
		},
		{
			name:     "missing_suffix",
			dir:      "testdata",
			filename: "missing.json",
			cfg:      Config{},
			errMsg:   "open testdata/missing.json: no such file or directory",
		},
		{
			name:     "all.json",
			dir:      "testdata",
			filename: "all.json",
			cfg: Config{
				Version:             1,
				ServiceLanguage:     "json",
				Tracing:             boolP(true),
				LogInjection:        boolP(true),
				HealthMetrics:       boolP(true),
				RuntimeMetrics:      boolP(true),
				TracingSamplingRate: floatp(1.0),
				TracingRateLimit:    intP(1),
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
				TracingAgentTimeout: intP(1),
				TracingHeaderTags: []TracingHeaderTagEntry{
					{
						Header:  "HEADER",
						TagName: "tag",
					},
				},
				TracingPartialFlushMinSpans: intP(1),
				TracingDebug:                boolP(true),
				TracingLogLevel:             stringP("debug"),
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
			name:     "default_name",
			dir:      "testdata",
			filename: "",
			cfg: Config{
				Version:         1,
				ServiceLanguage: "json",
				Tracing:         boolP(true),
				HealthMetrics:   boolP(true),
				RuntimeMetrics:  boolP(true),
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
				TracingAgentTimeout:         intP(1),
				TracingPartialFlushMinSpans: intP(1),
				TracingDebug:                boolP(true),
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
			dcr := DocumentConfigReader{
				Dir:      d.dir,
				Filename: d.filename,
			}
			cfg, err := dcr.GetConfig(context.Background(), "", "")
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

	// read it back, make sure it's identical and only MAX_FILE_SIZE
	inData, err := readFile(tempFile.Name())
	if err != nil {
		t.Fatal(err)
	}
	if len(inData) != maxFileSize {
		t.Error("expected 10K bytes only, got: ", len(inData))
	}
	if diff := cmp.Diff(data[:maxFileSize], inData); diff != "" {
		t.Error(diff)
	}
}

type ConfigReaderTester struct {
	Config Config
	Err    error
}

func (crt ConfigReaderTester) GetConfig(_ context.Context, _, _ string) (Config, error) {
	return crt.Config, crt.Err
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
			config, err := mcr.GetConfig(context.Background(), "", "")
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
