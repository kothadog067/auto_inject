package preload_go

import (
	"context"
	"github.com/google/go-cmp/cmp"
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
