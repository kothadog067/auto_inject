package preload_go

import (
	"testing"
)

func TestConfig_ToEnvs(t *testing.T) {
	type fields struct {
		TraceSampleRate       string
		TraceSamplingRules    string
		TraceRateLimit        string
		RuntimeMetricsEnabled string
		LogsInjection         string
		ProfilingEnabled      string
		Tags                  string
		ServiceMapping        string
		TraceDebug            string
		TraceLogLevel         string
	}
	tests := []struct {
		name     string
		fields   fields
		expected map[string]string
	}{
		{
			name:     "empty",
			fields:   fields{},
			expected: map[string]string{},
		},
		{
			name: "not empty",
			fields: fields{
				TraceSampleRate:       "0.5",
				TraceSamplingRules:    "[{'service': 'envoy-proxy','sample_rate': 0.1}]",
				TraceRateLimit:        "50",
				RuntimeMetricsEnabled: "true",
				LogsInjection:         "true",
				ProfilingEnabled:      "true",
				Tags:                  "key1:val1,key2:val2",
				ServiceMapping:        "mysql:my-mysql-service-name-db,pg:my-pg-service-name-db",
				TraceDebug:            "true",
				TraceLogLevel:         "debug",
			},
			expected: map[string]string{
				"DD_TRACE_SAMPLE_RATE":       "0.50",
				"DD_TRACE_SAMPLING_RULES":    "[{'service': 'envoy-proxy','sample_rate': 0.1}]",
				"DD_TRACE_RATE_LIMIT":        "50",
				"DD_RUNTIME_METRICS_ENABLED": "true",
				"DD_LOGS_INJECTION":          "true",
				"DD_PROFILING_ENABLED":       "true",
				"DD_TAGS":                    "key1:val1,key2:val2",
				"DD_SERVICE_MAPPING":         "mysql:my-mysql-service-name-db,pg:my-pg-service-name-db",
				"DD_TRACE_DEBUG":             "true",
				"DD_TRACE_LOG_LEVEL":         "debug",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			/*			c := LibraryConfigFile{
							TraceSampleRate:       tt.fields.TraceSampleRate,
							TraceSamplingRules:    tt.fields.TraceSamplingRules,
							TraceRateLimit:        tt.fields.TraceRateLimit,
							RuntimeMetricsEnabled: tt.fields.RuntimeMetricsEnabled,
							LogsInjection:         tt.fields.LogsInjection,
							ProfilingEnabled:      tt.fields.ProfilingEnabled,
							Tags:                  tt.fields.Tags,
							ServiceMapping:        tt.fields.ServiceMapping,
							TraceDebug:            tt.fields.TraceDebug,
							TraceLogLevel:         tt.fields.TraceLogLevel,
						}
						actualEnvs := c.ToEnvs()
						if diff := cmp.Diff(actualEnvs, tt.expected); diff != "" {
							t.Error(diff)
						}
			*/
		})
	}
}
