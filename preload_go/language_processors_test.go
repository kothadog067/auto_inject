package preload_go

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func Test_buildTraceHeaderTags(t *testing.T) {
	data := []struct {
		name string
		in   []TracingHeaderTagEntry
		out  string
	}{
		{
			name: "empty",
			in:   []TracingHeaderTagEntry{},
			out:  "",
		},
		{
			name: "one",
			in: []TracingHeaderTagEntry{
				{
					Header:  "HEADER1",
					TagName: "tag1",
				},
			},
			out: "HEADER1:tag1",
		},
		{
			name: "two",
			in: []TracingHeaderTagEntry{
				{
					Header:  "HEADER1",
					TagName: "tag1",
				},
				{
					Header:  "HEADER2",
					TagName: "tag2",
				},
			},
			out: "HEADER1:tag1, HEADER2:tag2",
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := buildTraceHeaderTags(d.in)
			if diff := cmp.Diff(result, d.out); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_buildTraceServiceMapping(t *testing.T) {
	data := []struct {
		name string
		in   []TracingServiceMapEntry
		out  string
	}{
		{
			name: "empty",
			in:   []TracingServiceMapEntry{},
			out:  "",
		},
		{
			name: "one",
			in: []TracingServiceMapEntry{
				{
					FromKey: "service1",
					ToName:  "new_name1",
				},
			},
			out: "service1:new_name1",
		},
		{
			name: "two",
			in: []TracingServiceMapEntry{
				{
					FromKey: "service1",
					ToName:  "new_name1",
				},
				{
					FromKey: "service2",
					ToName:  "new_name2",
				},
			},
			out: "service1:new_name1, service2:new_name2",
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := buildTraceServiceMapping(d.in)
			if diff := cmp.Diff(result, d.out); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestDotNet_Configuration(t *testing.T) {
	one := 1.0
	data := []struct {
		name   string
		in     Config
		outCmd []string
		outEnv []string
	}{
		{
			name:   "empty",
			in:     Config{},
			outCmd: nil,
			outEnv: nil,
		},
		{
			name: "everything",
			in: Config{
				Version:             1,
				ServiceLanguage:     ".net",
				Tracing:             boolP(true),
				LogInjection:        boolP(true),
				HealthMetrics:       boolP(true),
				RuntimeMetrics:      boolP(true),
				TracingSamplingRate: &one,
				TracingRateLimit:    intP(50),
				TracingTags:         []string{"tag=value", "tag2"},
				TracingServiceMapping: []TracingServiceMapEntry{
					{
						FromKey: "mysql",
						ToName:  "test-mysql",
					},
					{
						FromKey: "postgres",
						ToName:  "my-postgres",
					},
				},
				TracingAgentTimeout: intP(20),
				TracingHeaderTags: []TracingHeaderTagEntry{
					{
						Header:  "header1",
						TagName: "tag1",
					},
					{
						Header:  "header2",
						TagName: "tag2",
					},
				},
				TracingPartialFlushMinSpans:    intP(10),
				TracingDebug:                   boolP(true),
				TracingLogLevel:                stringP("debug"),
				TracingMethods:                 []string{"package.ClassName[method1,method2,...]", "AnonymousClass$1[call]", "package.ClassName[*]"},
				TracingPropagationStyleInject:  []string{"Datadog", "B3", "W3C"},
				TracingPropagationStyleExtract: []string{"Datadog", "B3", "W3C"},
				AdditionalEnvironmentVariables: []AdditionalEnvironmentVariable{
					{
						Key:   "env1",
						Value: "val1",
					},
					{
						Key:   "env2",
						Value: "val2",
					},
				},
			},
			outCmd: nil,
			outEnv: []string{
				"DD_TRACE_ENABLED=true",
				"DD_LOGS_INJECTION=true",
				"DD_RUNTIME_METRICS_ENABLED=true",
				"DD_TRACE_SAMPLE_RATE=1.00",
				"DD_TRACE_RATE_LIMIT=50",
				"DD_TAGS=tag=value,tag2",
				"DD_TRACE_SERVICE_MAPPING=mysql:test-mysql, postgres:my-postgres",
				"DD_TRACE_HEADER_TAGS=header1:tag1, header2:tag2",
				"DD_TRACE_PARTIAL_FLUSH_MIN_SPANS=10",
				"DD_TRACE_DEBUG=true",
				"DD_TRACE_METHODS=package.ClassName[method1,method2,...];AnonymousClass$1[call];package.ClassName[*]",
				"DD_PROPAGATION_STYLE_INJECT=Datadog,B3,W3C",
				"DD_PROPAGATION_STYLE_EXTRACT=Datadog,B3,W3C",
				"env1=val1",
				"env2=val2",
			},
		},
	}
	dn := DotNet{}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			outCmd, outEnv := dn.Configuration(d.in)
			if diff := cmp.Diff(outCmd, d.outCmd); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(outEnv, d.outEnv); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestJava_Configuration(t *testing.T) {
	one := 1.0
	data := []struct {
		name   string
		in     Config
		outCmd []string
		outEnv []string
	}{
		{
			name:   "empty",
			in:     Config{},
			outCmd: nil,
			outEnv: nil,
		},
		{
			name: "everything",
			in: Config{
				Version:             1,
				ServiceLanguage:     "java",
				Tracing:             boolP(true),
				LogInjection:        boolP(true),
				HealthMetrics:       boolP(true),
				RuntimeMetrics:      boolP(true),
				TracingSamplingRate: &one,
				TracingRateLimit:    intP(50),
				TracingTags:         []string{"tag=value", "tag2"},
				TracingServiceMapping: []TracingServiceMapEntry{
					{
						FromKey: "mysql",
						ToName:  "test-mysql",
					},
					{
						FromKey: "postgres",
						ToName:  "my-postgres",
					},
				},
				TracingAgentTimeout: intP(20),
				TracingHeaderTags: []TracingHeaderTagEntry{
					{
						Header:  "header1",
						TagName: "tag1",
					},
					{
						Header:  "header2",
						TagName: "tag2",
					},
				},
				TracingPartialFlushMinSpans:    intP(10),
				TracingDebug:                   boolP(true),
				TracingLogLevel:                stringP("debug"),
				TracingMethods:                 []string{"package.ClassName[method1,method2,...]", "AnonymousClass$1[call]", "package.ClassName[*]"},
				TracingPropagationStyleInject:  []string{"Datadog", "B3", "W3C"},
				TracingPropagationStyleExtract: []string{"Datadog", "B3", "W3C"},
				AdditionalEnvironmentVariables: []AdditionalEnvironmentVariable{
					{
						Key:   "env1",
						Value: "val1",
					},
					{
						Key:   "env2",
						Value: "val2",
					},
				},
			},
			outCmd: nil,
			outEnv: []string{
				"DD_TRACE_ENABLED=true",
				"DD_LOGS_INJECTION=true",
				"DD_TRACE_HEALTH_METRICS_ENABLED=true",
				"DD_TRACE_SAMPLE_RATE=1.00",
				"DD_TAGS=tag=value,tag2",
				"DD_SERVICE_MAPPING=mysql:test-mysql, postgres:my-postgres",
				"DD_TRACE_AGENT_TIMEOUT=20",
				"DD_TRACE_HEADER_TAGS=header1:tag1, header2:tag2",
				"DD_TRACE_PARTIAL_FLUSH_MIN_SPANS=10",
				"DD_TRACE_METHODS=package.ClassName[method1,method2,...];AnonymousClass$1[call];package.ClassName[*]",
				"env1=val1",
				"env2=val2",
			},
		},
	}
	j := Java{}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			outCmd, outEnv := j.Configuration(d.in)
			if diff := cmp.Diff(outCmd, d.outCmd); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(outEnv, d.outEnv); diff != "" {
				t.Error(diff)
			}
		})
	}
}
func TestMVN_Configuration(t *testing.T) {
	one := 1.0
	data := []struct {
		name   string
		in     Config
		outCmd []string
		outEnv []string
	}{
		{
			name:   "empty",
			in:     Config{},
			outCmd: nil,
			outEnv: nil,
		},
		{
			name: "everything",
			in: Config{
				Version:             1,
				ServiceLanguage:     "java",
				Tracing:             boolP(true),
				LogInjection:        boolP(true),
				HealthMetrics:       boolP(true),
				RuntimeMetrics:      boolP(true),
				TracingSamplingRate: &one,
				TracingRateLimit:    intP(50),
				TracingTags:         []string{"tag=value", "tag2"},
				TracingServiceMapping: []TracingServiceMapEntry{
					{
						FromKey: "mysql",
						ToName:  "test-mysql",
					},
					{
						FromKey: "postgres",
						ToName:  "my-postgres",
					},
				},
				TracingAgentTimeout: intP(20),
				TracingHeaderTags: []TracingHeaderTagEntry{
					{
						Header:  "header1",
						TagName: "tag1",
					},
					{
						Header:  "header2",
						TagName: "tag2",
					},
				},
				TracingPartialFlushMinSpans:    intP(10),
				TracingDebug:                   boolP(true),
				TracingLogLevel:                stringP("debug"),
				TracingMethods:                 []string{"package.ClassName[method1,method2,...]", "AnonymousClass$1[call]", "package.ClassName[*]"},
				TracingPropagationStyleInject:  []string{"Datadog", "B3", "W3C"},
				TracingPropagationStyleExtract: []string{"Datadog", "B3", "W3C"},
				AdditionalEnvironmentVariables: []AdditionalEnvironmentVariable{
					{
						Key:   "env1",
						Value: "val1",
					},
					{
						Key:   "env2",
						Value: "val2",
					},
				},
			},
			outCmd: nil,
			outEnv: []string{
				"DD_TRACE_ENABLED=true",
				"DD_LOGS_INJECTION=true",
				"DD_TRACE_HEALTH_METRICS_ENABLED=true",
				"DD_TRACE_SAMPLE_RATE=1.00",
				"DD_TAGS=tag=value,tag2",
				"DD_SERVICE_MAPPING=mysql:test-mysql, postgres:my-postgres",
				"DD_TRACE_AGENT_TIMEOUT=20",
				"DD_TRACE_HEADER_TAGS=header1:tag1, header2:tag2",
				"DD_TRACE_PARTIAL_FLUSH_MIN_SPANS=10",
				"DD_TRACE_METHODS=package.ClassName[method1,method2,...];AnonymousClass$1[call];package.ClassName[*]",
				"env1=val1",
				"env2=val2",
			},
		},
	}
	m := MVN{}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			outCmd, outEnv := m.Configuration(d.in)
			if diff := cmp.Diff(outCmd, d.outCmd); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(outEnv, d.outEnv); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNode_Configuration(t *testing.T) {
	one := 1.0
	data := []struct {
		name   string
		in     Config
		outCmd []string
		outEnv []string
	}{
		{
			name:   "empty",
			in:     Config{},
			outCmd: nil,
			outEnv: nil,
		},
		{
			name: "everything",
			in: Config{
				Version:             1,
				ServiceLanguage:     "java",
				Tracing:             boolP(true),
				LogInjection:        boolP(true),
				HealthMetrics:       boolP(true),
				RuntimeMetrics:      boolP(true),
				TracingSamplingRate: &one,
				TracingRateLimit:    intP(50),
				TracingTags:         []string{"tag=value", "tag2"},
				TracingServiceMapping: []TracingServiceMapEntry{
					{
						FromKey: "mysql",
						ToName:  "test-mysql",
					},
					{
						FromKey: "postgres",
						ToName:  "my-postgres",
					},
				},
				TracingAgentTimeout: intP(20),
				TracingHeaderTags: []TracingHeaderTagEntry{
					{
						Header:  "header1",
						TagName: "tag1",
					},
					{
						Header:  "header2",
						TagName: "tag2",
					},
				},
				TracingPartialFlushMinSpans:    intP(10),
				TracingDebug:                   boolP(true),
				TracingLogLevel:                stringP("debug"),
				TracingMethods:                 []string{"package.ClassName[method1,method2,...]", "AnonymousClass$1[call]", "package.ClassName[*]"},
				TracingPropagationStyleInject:  []string{"Datadog", "B3", "W3C"},
				TracingPropagationStyleExtract: []string{"Datadog", "B3", "W3C"},
				AdditionalEnvironmentVariables: []AdditionalEnvironmentVariable{
					{
						Key:   "env1",
						Value: "val1",
					},
					{
						Key:   "env2",
						Value: "val2",
					},
				},
			},
			outCmd: nil,
			outEnv: []string{
				"DD_TRACING_ENABLED=true",
				"DD_LOGS_INJECTION=true",
				"DD_RUNTIME_METRICS_ENABLED=true",
				"DD_TRACE_SAMPLE_RATE=1.00",
				"DD_TRACE_RATE_LIMIT=50",
				"DD_TAGS=tag=value,tag2",
				"DD_SERVICE_MAPPING=mysql:test-mysql, postgres:my-postgres",
				"DD_TRACE_PARTIAL_FLUSH_MIN_SPANS=10",
				"DD_TRACE_DEBUG=true",
				"DD_TRACE_LOG_LEVEL=debug",
				"env1=val1",
				"env2=val2",
			},
		},
	}
	n := Node{}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			outCmd, outEnv := n.Configuration(d.in)
			if diff := cmp.Diff(outCmd, d.outCmd); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(outEnv, d.outEnv); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestPython_Configuration(t *testing.T) {
	one := 1.0
	data := []struct {
		name   string
		in     Config
		outCmd []string
		outEnv []string
	}{
		{
			name:   "empty",
			in:     Config{},
			outCmd: nil,
			outEnv: nil,
		},
		{
			name: "everything",
			in: Config{
				Version:             1,
				ServiceLanguage:     "python",
				Tracing:             boolP(true),
				LogInjection:        boolP(true),
				HealthMetrics:       boolP(true),
				RuntimeMetrics:      boolP(true),
				TracingSamplingRate: &one,
				TracingRateLimit:    intP(50),
				TracingTags:         []string{"tag=value", "tag2"},
				TracingServiceMapping: []TracingServiceMapEntry{
					{
						FromKey: "mysql",
						ToName:  "test-mysql",
					},
					{
						FromKey: "postgres",
						ToName:  "my-postgres",
					},
				},
				TracingAgentTimeout: intP(20),
				TracingHeaderTags: []TracingHeaderTagEntry{
					{
						Header:  "header1",
						TagName: "tag1",
					},
					{
						Header:  "header2",
						TagName: "tag2",
					},
				},
				TracingPartialFlushMinSpans:    intP(10),
				TracingDebug:                   boolP(true),
				TracingLogLevel:                stringP("debug"),
				TracingMethods:                 []string{"package.ClassName[method1,method2,...]", "AnonymousClass$1[call]", "package.ClassName[*]"},
				TracingPropagationStyleInject:  []string{"Datadog", "B3", "W3C"},
				TracingPropagationStyleExtract: []string{"Datadog", "B3", "W3C"},
				AdditionalEnvironmentVariables: []AdditionalEnvironmentVariable{
					{
						Key:   "env1",
						Value: "val1",
					},
					{
						Key:   "env2",
						Value: "val2",
					},
				},
			},
			outCmd: nil,
			outEnv: []string{
				"DD_TRACE_ENABLED=true",
				"DD_LOGS_INJECTION=true",
				"DD_RUNTIME_METRICS_ENABLED=true",
				"DD_TRACE_SAMPLE_RATE=1.00",
				"DD_TRACE_RATE_LIMIT=50",
				"DD_TAGS=tag=value,tag2",
				"DD_TRACE_AGENT_TIMEOUT_SECONDS=20",
				"DD_SERVICE_MAPPING=mysql:test-mysql, postgres:my-postgres",
				"DD_TRACE_HEADER_TAGS=header1:tag1, header2:tag2",
				"DD_TRACE_PARTIAL_FLUSH_MIN_SPANS=10",
				"DD_TRACE_DEBUG=true",
				"DD_TRACE_PROPAGATION_STYLE_INJECT=Datadog,B3,W3C",
				"DD_TRACE_PROPAGATION_STYLE_EXTRACT=Datadog,B3,W3C",
				"env1=val1",
				"env2=val2",
			},
		},
	}
	dn := Python{}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			outCmd, outEnv := dn.Configuration(d.in)
			if diff := cmp.Diff(outCmd, d.outCmd); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(outEnv, d.outEnv); diff != "" {
				t.Error(diff)
			}
		})
	}
}
