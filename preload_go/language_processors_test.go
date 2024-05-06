package preload_go

import (
	"io"
	"os"
	"testing"

	"go.uber.org/zap"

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
		props  ConfigProps
		in     Config
		pi     ProcessInfo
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
			props: ConfigProps{
				ServiceProps: ServiceProps{DDName: "serviceA"},
			},
			in: Config{
				Version:             1,
				ServiceLanguage:     ".net",
				Tracing:             MakePointer(true),
				LogInjection:        MakePointer(true),
				HealthMetrics:       MakePointer(true),
				RuntimeMetrics:      MakePointer(true),
				TracingSamplingRate: &one,
				TracingRateLimit:    MakePointer(50),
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
				TracingAgentTimeout: MakePointer(20),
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
				TracingPartialFlushMinSpans:    MakePointer(10),
				TracingDebug:                   MakePointer(true),
				TracingLogLevel:                MakePointer("debug"),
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
			pi: ProcessInfo{
				Envs: []string{
					"DD_PROFILING_ALLOWLIST=serviceB,serviceA,serviceC",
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
				"DD_PROFILING_ENABLED=true",
				"env1=val1",
				"env2=val2",
			},
		},
		{
			name: "profiling-notallowed",
			props: ConfigProps{
				ServiceProps: ServiceProps{DDName: "serviceA"},
			},
			in: Config{
				Version:             1,
				ServiceLanguage:     ".net",
				Tracing:             MakePointer(true),
				LogInjection:        MakePointer(true),
				HealthMetrics:       MakePointer(true),
				RuntimeMetrics:      MakePointer(true),
				TracingSamplingRate: &one,
				TracingRateLimit:    MakePointer(50),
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
				TracingAgentTimeout: MakePointer(20),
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
				TracingPartialFlushMinSpans:    MakePointer(10),
				TracingDebug:                   MakePointer(true),
				TracingLogLevel:                MakePointer("debug"),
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
			pi: ProcessInfo{
				Envs: []string{
					"DD_PROFILING_ALLOWLIST=serviceB,serviceC",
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
			outCmd, outEnv := dn.Configuration(d.props, d.in, d.pi)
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
		props  ConfigProps
		in     Config
		pi     ProcessInfo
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
			props: ConfigProps{
				ServiceProps: ServiceProps{DDName: "serviceA"},
			},
			in: Config{
				Version:             1,
				ServiceLanguage:     "java",
				Tracing:             MakePointer(true),
				LogInjection:        MakePointer(true),
				HealthMetrics:       MakePointer(true),
				RuntimeMetrics:      MakePointer(true),
				TracingSamplingRate: &one,
				TracingRateLimit:    MakePointer(50),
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
				TracingAgentTimeout: MakePointer(20),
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
				TracingPartialFlushMinSpans:    MakePointer(10),
				TracingDebug:                   MakePointer(true),
				TracingLogLevel:                MakePointer("debug"),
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
			pi: ProcessInfo{
				Envs: []string{
					"DD_PROFILING_ALLOWLIST=serviceB,serviceA,serviceC",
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
				"DD_PROFILING_ENABLED=true",
				"env1=val1",
				"env2=val2",
			},
		},
		{
			name: "profiling-notallowed",
			props: ConfigProps{
				ServiceProps: ServiceProps{DDName: "serviceA"},
			},
			in: Config{
				Version:             1,
				ServiceLanguage:     "java",
				Tracing:             MakePointer(true),
				LogInjection:        MakePointer(true),
				HealthMetrics:       MakePointer(true),
				RuntimeMetrics:      MakePointer(true),
				TracingSamplingRate: &one,
				TracingRateLimit:    MakePointer(50),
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
				TracingAgentTimeout: MakePointer(20),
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
				TracingPartialFlushMinSpans:    MakePointer(10),
				TracingDebug:                   MakePointer(true),
				TracingLogLevel:                MakePointer("debug"),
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
			pi: ProcessInfo{
				Envs: []string{
					"DD_PROFILING_ALLOWLIST=serviceB,serviceC",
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
	j := Java{Logger: zap.NewNop()}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			outCmd, outEnv := j.Configuration(d.props, d.in, d.pi)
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
		props  ConfigProps
		in     Config
		pi     ProcessInfo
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
				Tracing:             MakePointer(true),
				LogInjection:        MakePointer(true),
				HealthMetrics:       MakePointer(true),
				RuntimeMetrics:      MakePointer(true),
				TracingSamplingRate: &one,
				TracingRateLimit:    MakePointer(50),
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
				TracingAgentTimeout: MakePointer(20),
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
				TracingPartialFlushMinSpans:    MakePointer(10),
				TracingDebug:                   MakePointer(true),
				TracingLogLevel:                MakePointer("debug"),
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
			outCmd, outEnv := m.Configuration(d.props, d.in, d.pi)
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
		props  ConfigProps
		pi     ProcessInfo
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
			props: ConfigProps{
				ServiceProps: ServiceProps{DDName: "serviceA"},
			},
			in: Config{
				Version:             1,
				ServiceLanguage:     "java",
				Tracing:             MakePointer(true),
				LogInjection:        MakePointer(true),
				HealthMetrics:       MakePointer(true),
				RuntimeMetrics:      MakePointer(true),
				TracingSamplingRate: &one,
				TracingRateLimit:    MakePointer(50),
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
				TracingAgentTimeout: MakePointer(20),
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
				TracingPartialFlushMinSpans:    MakePointer(10),
				TracingDebug:                   MakePointer(true),
				TracingLogLevel:                MakePointer("debug"),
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
			pi: ProcessInfo{
				Envs: []string{
					"DD_PROFILING_ALLOWLIST=serviceB,serviceA,serviceC",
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
				"DD_PROFILING_ENABLED=true",
				"env1=val1",
				"env2=val2",
			},
		},
		{
			name: "profiling-notallowed",
			props: ConfigProps{
				ServiceProps: ServiceProps{DDName: "serviceA"},
			},
			in: Config{
				Version:             1,
				ServiceLanguage:     "java",
				Tracing:             MakePointer(true),
				LogInjection:        MakePointer(true),
				HealthMetrics:       MakePointer(true),
				RuntimeMetrics:      MakePointer(true),
				TracingSamplingRate: &one,
				TracingRateLimit:    MakePointer(50),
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
				TracingAgentTimeout: MakePointer(20),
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
				TracingPartialFlushMinSpans:    MakePointer(10),
				TracingDebug:                   MakePointer(true),
				TracingLogLevel:                MakePointer("debug"),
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
			pi: ProcessInfo{
				Envs: []string{
					"DD_PROFILING_ALLOWLIST=serviceB,serviceC",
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
	n := Node{Logger: zap.NewNop()}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			outCmd, outEnv := n.Configuration(d.props, d.in, d.pi)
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
		props  ConfigProps
		in     Config
		pi     ProcessInfo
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
			props: ConfigProps{
				ServiceProps: ServiceProps{DDName: "serviceA"},
			},
			in: Config{
				Version:             1,
				ServiceLanguage:     "python",
				Tracing:             MakePointer(true),
				LogInjection:        MakePointer(true),
				HealthMetrics:       MakePointer(true),
				RuntimeMetrics:      MakePointer(true),
				TracingSamplingRate: &one,
				TracingRateLimit:    MakePointer(50),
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
				TracingAgentTimeout: MakePointer(20),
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
				TracingPartialFlushMinSpans:    MakePointer(10),
				TracingDebug:                   MakePointer(true),
				TracingLogLevel:                MakePointer("debug"),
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
			pi: ProcessInfo{
				Envs: []string{
					"DD_PROFILING_ALLOWLIST=serviceB,serviceA,serviceC",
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
				"DD_PROFILING_ENABLED=true",
				"env1=val1",
				"env2=val2",
			},
		},
		{
			name: "profiling-notallowed",
			props: ConfigProps{
				ServiceProps: ServiceProps{DDName: "serviceA"},
			},
			in: Config{
				Version:             1,
				ServiceLanguage:     "python",
				Tracing:             MakePointer(true),
				LogInjection:        MakePointer(true),
				HealthMetrics:       MakePointer(true),
				RuntimeMetrics:      MakePointer(true),
				TracingSamplingRate: &one,
				TracingRateLimit:    MakePointer(50),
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
				TracingAgentTimeout: MakePointer(20),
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
				TracingPartialFlushMinSpans:    MakePointer(10),
				TracingDebug:                   MakePointer(true),
				TracingLogLevel:                MakePointer("debug"),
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
			pi: ProcessInfo{
				Envs: []string{
					"DD_PROFILING_ALLOWLIST=serviceB,serviceC",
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
			outCmd, outEnv := dn.Configuration(d.props, d.in, d.pi)
			if diff := cmp.Diff(outCmd, d.outCmd); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(outEnv, d.outEnv); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestBuildPackJava_Match(t *testing.T) {
	bpj := BuildPackJava{Java{Logger: zap.NewNop()}}
	data := []struct {
		name     string
		props    ConfigProps
		expected bool
	}{
		{
			name: "works",
			props: ConfigProps{
				Env:          "",
				ServiceProps: ServiceProps{},
				Version:      "",
				ContainerProps: ContainerProps{
					Labels: map[string]string{
						"io.buildpacks.build.metadata": `{"buildpacks":[{"id":"paketo-buildpacks/ca-certificates","version":"3.6.0","homepage":"https://github.com/paketo-buildpacks/ca-certificates"},{"id":"paketo-buildpacks/bellsoft-liberica","version":"9.11.0","homepage":"https://github.com/paketo-buildpacks/bellsoft-liberica"},{"id":"paketo-buildpacks/syft","version":"1.26.0","homepage":"https://github.com/paketo-buildpacks/syft"},{"id":"paketo-buildpacks/executable-jar","version":"6.6.2","homepage":"https://github.com/paketo-buildpacks/executable-jar"},{"id":"paketo-buildpacks/dist-zip","version":"5.5.2","homepage":"https://github.com/paketo-buildpacks/dist-zip"},{"id":"paketo-buildpacks/spring-boot","version":"5.23.0","homepage":"https://github.com/paketo-buildpacks/spring-boot"}],"launcher":{"version":"0.16.0","source":{"git":{"repository":"github.com/buildpacks/lifecycle","commit":"1398dfa3"}}},"processes":[{"type":"executable-jar","command":"java","args":["org.springframework.boot.loader.JarLauncher"],"direct":true,"buildpackID":"paketo-buildpacks/executable-jar"},{"type":"task","command":"java","args":["org.springframework.boot.loader.JarLauncher"],"direct":true,"buildpackID":"paketo-buildpacks/executable-jar"},{"type":"web","command":"java","args":["org.springframework.boot.loader.JarLauncher"],"direct":true,"buildpackID":"paketo-buildpacks/executable-jar"}],"buildpack-default-process-type":"web"}`,
					},
				},
			},
			expected: true,
		},
		{
			name: "missing",
			props: ConfigProps{
				Env:          "",
				ServiceProps: ServiceProps{},
				Version:      "",
				ContainerProps: ContainerProps{
					Labels: map[string]string{},
				},
			},
			expected: false,
		},
		{
			name: "bad_json",
			props: ConfigProps{
				Env:          "",
				ServiceProps: ServiceProps{},
				Version:      "",
				ContainerProps: ContainerProps{
					Labels: map[string]string{
						"io.buildpacks.build.metadata": `{"buildpac`,
					},
				},
			},
			expected: false,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := bpj.Match(d.props, ProcessInfo{})
			if result != d.expected {
				t.Error("expected", d.expected, "got", result)
			}
		})
	}
}

func TestBuildPackJava_LanguageSupport(t *testing.T) {
	bpj := BuildPackJava{Java{Logger: zap.NewNop()}}
	args, env := bpj.LanguageSupport()
	if args != nil {
		t.Error("expected nil args")
	}
	if diff := cmp.Diff(env, []string{
		"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
		"DD_TRACE_AGENT_URL=unix:///opt/datadog/apm/inject/run/apm.socket",
	}); diff != "" {
		t.Error(diff)
	}
}

func TestPythonScript_Match(t *testing.T) {
	ps := PythonScript{}
	data := []struct {
		name   string
		inFile string
		match  bool
	}{
		{
			name:   "gunicorn",
			inFile: "testdata/match/gunicorn",
			match:  true,
		},
		{
			name:   "tiny",
			inFile: "testdata/match/python_script",
			match:  true,
		},
		{
			name:   "ruby",
			inFile: "testdata/match/ruby_script",
			match:  false,
		},
		{
			name:   "not_script",
			inFile: "testdata/match/sample",
			match:  false,
		},
		{
			name:   "no_file",
			inFile: "testdata/match/no_file",
			match:  false,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			match := ps.Match(ConfigProps{}, ProcessInfo{
				FileName: d.inFile,
				Args:     nil,
				Envs:     nil,
			})
			if match != d.match {
				t.Errorf("expected %v, got %v", d.match, match)
			}
		})
	}
}

func stubFindFile(string) (io.ReadCloser, bool) {
	return nil, false
}

func TestIgnoreJava(t *testing.T) {
	bpj := Java{Logger: zap.NewNop()}
	data := []struct {
		name              string
		cmd               string
		args              []string
		java_ignored_args []string
		result            bool
	}{
		{
			name:              "match_ignore_builtIn",
			cmd:               "/usr/local/bin/java",
			args:              []string{"java", "-version"},
			java_ignored_args: []string{},
			result:            true,
		},
		{
			name:              "match_nothing",
			cmd:               "/usr/local/bin/java",
			args:              []string{"java", "-jar", "Foo.jar"},
			java_ignored_args: []string{},
			result:            false,
		},
		{
			name:              "match_ignore_by_user_args",
			cmd:               "/usr/local/bin/java",
			args:              []string{"java", "-DTEST=1", "-jar", "Foo.jar"},
			java_ignored_args: []string{"-DTEST=2", "-DTEST=1"},
			result:            true,
		},
		{
			name:              "match_nothing_by_user_args",
			cmd:               "/usr/local/bin/java",
			args:              []string{"java", "-DTEST=1", "-jar", "Foo.jar"},
			java_ignored_args: []string{"-DTEST=2", "-DTEST=11"},
			result:            false,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := bpj.Ignore(d.args, []string{""}, IgnoredArguments{Java: d.java_ignored_args}, stubFindFile)
			if diff := cmp.Diff(result, d.result); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func dotNetTestFindFileBuilder(directory string) func(string) (io.ReadCloser, bool) {
	return func(name string) (io.ReadCloser, bool) {
		f, err := os.Open("testdata/dotnettest/" + directory + "/" + name)
		if err != nil {
			return nil, false
		}
		return f, true
	}
}

func TestMatchDotNetBinary(t *testing.T) {
	bpj := DotNetBinary{}
	data := []struct {
		name      string
		file      string
		directory string
		result    bool
	}{
		{name: "is_dot_net", file: "is_dot_net", directory: "binary_only", result: true},
		{name: "is_not_dot_net", file: "is_not_dot_net", directory: "not_dot_net", result: false},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := bpj.Match(ConfigProps{}, ProcessInfo{
				FileName: d.file,
				Args:     nil,
				Envs:     nil,
				FindFile: dotNetTestFindFileBuilder(d.directory),
			})
			if diff := cmp.Diff(result, d.result); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestIgnoreDotnet(t *testing.T) {
	bpj := DotNet{}
	data := []struct {
		name              string
		cmd               string
		args              []string
		dotnetIgnoredArgs []string
		directory         string
		result            bool
	}{
		{
			name:   "match_builtin_ignore",
			cmd:    "dotnet",
			args:   []string{"dotnet", "build", "-c", "Release"},
			result: true,
		},
		{
			name:   "match_nothing",
			cmd:    "dotnet",
			args:   []string{"dotnet", "MinimalWebApp.dll"},
			result: false,
		},
		{
			name:   "match_nothing_with_build_as_run_parameter",
			cmd:    "dotnet",
			args:   []string{"dotnet", "run", "--", "-p", "build"},
			result: false,
		},
		{
			name:              "match_arg_ignore_by_user",
			cmd:               "dotnet",
			args:              []string{"dotnet", "run", "--", "-p", "build"},
			dotnetIgnoredArgs: []string{"build"},
			result:            true,
		},
		{
			name:              "no_match_arg_ignore_by_user",
			cmd:               "dotnet",
			args:              []string{"dotnet", "run", "--", "-p", "build"},
			dotnetIgnoredArgs: []string{"builds"},
			result:            false,
		},
		{
			name:              "match_arg_ignore_by_user2",
			cmd:               "dotnet",
			args:              []string{"dotnet", "run", "--", "-p", "/Users/user/Pictures"},
			dotnetIgnoredArgs: []string{"/Users/user/Pictures"},
			result:            true,
		},
		{
			name:              "match_arg_ignore_by_user3",
			cmd:               "dotnet",
			args:              []string{"dotnet", "run", "/MySetting:SomeValue=123"},
			dotnetIgnoredArgs: []string{"/MySetting:SomeValue=123"},
			result:            true,
		},
		{
			name:      "no_ignore_binary_dll",
			cmd:       "is_dot_net",
			args:      []string{"is_dot_net"},
			directory: "binary_dll",
			result:    false,
		},
		{
			name:      "ignore_binary_dll_instrumented",
			cmd:       "is_dot_net",
			args:      []string{"is_dot_net"},
			directory: "binary_dll_instrumented",
			result:    true,
		},
		{
			name:      "ignore_binary_dll_instrumented_dd",
			cmd:       "is_dot_net",
			args:      []string{"is_dot_net"},
			directory: "binary_dll_instrumented_dd",
			result:    true,
		},
		{
			name:      "no_ignore_binary_only",
			cmd:       "is_dot_net",
			args:      []string{"is_dot_net"},
			directory: "binary_only",
			result:    false,
		},
		{
			name:      "ignore_binary_only_instrumented",
			cmd:       "is_dot_net_instrumented",
			args:      []string{"is_dot_net_instrumented"},
			directory: "binary_only_instrumented",
			result:    true,
		},
		{
			name:      "no_ignore_dotnet_launcher",
			cmd:       "dotnet",
			args:      []string{"dotnet", "is_dot_net.dll"},
			directory: "dotnet_launcher",
			result:    false,
		},
		{
			name:      "ignore_dotnet_launcher_instrumented",
			cmd:       "dotnet",
			args:      []string{"dotnet", "is_dot_net.dll"},
			directory: "dotnet_launcher_instrumented",
			result:    true,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := bpj.Ignore(d.args, []string{""}, IgnoredArguments{DotNet: d.dotnetIgnoredArgs}, dotNetTestFindFileBuilder(d.directory))
			if diff := cmp.Diff(result, d.result); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestIgnorePython(t *testing.T) {
	bpj := Python{}
	data := []struct {
		name                string
		cmd                 string
		args                []string
		python_ignored_args []string
		result              bool
	}{
		{
			name:   "match_nothing",
			cmd:    "python",
			args:   []string{"python", "-c", "print('Real Python')"},
			result: false,
		},
		{
			name:                "match_ignore",
			cmd:                 "python",
			args:                []string{"python", "myscript.py", "arg1", "arg2", "arg3"},
			python_ignored_args: []string{"arg1", "arg33", "arg55"},
			result:              true,
		},
		{
			name:                "match_ignore_python2",
			cmd:                 "python2",
			args:                []string{"python2", "myscript.py", "arg1", "arg2", "arg3"},
			python_ignored_args: []string{"arg1", "arg33", "arg55"},
			result:              true,
		},
		{
			name:                "match_ignore_python3",
			cmd:                 "python3",
			args:                []string{"python3", "myscript.py", "arg1", "arg2", "arg3"},
			python_ignored_args: []string{"arg1", "arg33", "arg55"},
			result:              true,
		},
		{
			name:                "match_nothing_by_user",
			cmd:                 "python",
			args:                []string{"python", "myscript.py", "arg1", "arg2", "arg3"},
			python_ignored_args: []string{"arg11", "arg33", "arg55"},
			result:              false,
		},
		{
			name:                "match_ignore_2",
			cmd:                 "python",
			args:                []string{"python", "myscript.py", "--help"},
			python_ignored_args: []string{"--help"},
			result:              true,
		},
		{
			name:   "ignore_ansible",
			cmd:    "/usr/bin/python3",
			args:   []string{"/usr/bin/python3", "/home/vagrant/.ansible/tmp/ansible-tmp-1709647408.640815-1623174-195895758808250/AnsiballZ_command.py"},
			result: true,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := bpj.Ignore(d.args, []string{""}, IgnoredArguments{Python: d.python_ignored_args}, stubFindFile)
			if diff := cmp.Diff(result, d.result); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestIgnoreNodejs(t *testing.T) {
	bpj := Node{Logger: zap.NewNop()}
	data := []struct {
		name              string
		cmd               string
		args              []string
		node_ignored_args []string
		result            bool
	}{
		{
			name:   "match_nothing",
			cmd:    "node",
			args:   []string{"node", "example.js", "-a", "-b", "-c"},
			result: false,
		},
		{
			name:              "match_ignore_by_user",
			cmd:               "node",
			args:              []string{"node", "example.js", "-a", "-b", "-c"},
			node_ignored_args: []string{"-c"},
			result:            true,
		},
		{
			name:              "match_ignore_by_user_2",
			cmd:               "node",
			args:              []string{"node", "example.js", "-a", "-b", "-c"},
			node_ignored_args: []string{"-a", "-b", "-c", "-d"},
			result:            true,
		},
		{
			name:              "match_nothing_by_user",
			cmd:               "node",
			args:              []string{"node", "example.js", "-a", "-b", "-c"},
			node_ignored_args: []string{"-w", "-x", "-y", "-z"},
			result:            false,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := bpj.Ignore(d.args, []string{""}, IgnoredArguments{Node: d.node_ignored_args}, stubFindFile)
			if diff := cmp.Diff(result, d.result); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestIgnoreRuby(t *testing.T) {
	bpj := Ruby{}
	data := []struct {
		name              string
		cmd               string
		args              []string
		ruby_ignored_args []string
		result            bool
	}{
		{
			name:   "match_nothing",
			cmd:    "ruby",
			args:   []string{"ruby", "-w", "-", "Hello World"},
			result: false,
		},
		{
			name:   "match_nothing_1",
			cmd:    "ruby",
			args:   []string{"ruby", "my_cat.rb", "test1", "test2"},
			result: false,
		},
		{
			name:              "match_ignore_by_user",
			cmd:               "ruby",
			args:              []string{"ruby", "my_cat.rb", "test1", "test2"},
			ruby_ignored_args: []string{"test2"},
			result:            true,
		},
		{
			name:              "match_nothing_by_user",
			cmd:               "ruby",
			args:              []string{"ruby", "my_cat.rb", "test1", "test2"},
			ruby_ignored_args: []string{"test22"},
			result:            false,
		},

		{
			name:              "match_ignore_by_user_1",
			cmd:               "ruby",
			args:              []string{"ruby", "names.rb", "--name", "pepe"},
			ruby_ignored_args: []string{"--name"},
			result:            true,
		},
		{
			name:              "match_bundle_nothing",
			cmd:               "bundle",
			args:              []string{"bundle", "config", "build.pg", "--with-pg-config=/path/to/pg_config"},
			ruby_ignored_args: []string{"test2"},
			result:            false,
		},
		{
			name:              "match_bundle_ignore",
			cmd:               "bundle",
			args:              []string{"bundle", "config", "build.pg", "--with-pg-config=/path/to/pg_config"},
			ruby_ignored_args: []string{"--with-pg-config=/path/to/pg_config"},
			result:            true,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := bpj.Ignore(d.args, []string{""}, IgnoredArguments{Ruby: d.ruby_ignored_args}, stubFindFile)
			if diff := cmp.Diff(result, d.result); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNodeIgnore(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	data := []struct {
		name   string
		env    []string
		result bool
	}{
		{
			name:   "empty_env",
			env:    nil,
			result: false,
		},
		{
			name:   "env_no_pwd",
			env:    []string{"FOO=BAR", "ABC=123"},
			result: false,
		},
		{
			name:   "env_has_pwd_no_pj",
			env:    []string{"FOO=BAR", "ABC=123", "PWD=" + dir + "/testdata/pkgjson/no_pj"},
			result: false,
		},
		{
			name:   "env_has_pwd_has_pj_no_trace",
			env:    []string{"FOO=BAR", "ABC=123", "PWD=" + dir + "/testdata/pkgjson/has_pj/no_trace"},
			result: false,
		},
		{
			name:   "env_has_pwd_has_pj_has_trace",
			env:    []string{"FOO=BAR", "ABC=123", "PWD=" + dir + "/testdata/pkgjson/has_pj/has_trace"},
			result: true,
		},
		{
			name:   "env_has_pwd_has_pj_has_parent_trace",
			env:    []string{"FOO=BAR", "ABC=123", "PWD=" + dir + "/testdata/pkgjson/has_pj/pj_parent"},
			result: true,
		},
	}
	n := Node{Logger: zap.NewNop()}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := n.Ignore(nil, d.env, IgnoredArguments{}, stubFindFile)
			if d.result != result {
				t.Errorf("expected %v, got %v", d.result, result)
			}
		})
	}
}

func TestJava_GenerateDDService(t *testing.T) {
	data := []struct {
		name   string
		args   []string
		result bool
	}{
		{
			name:   "simple",
			args:   []string{"java", "-jar", "myapp.jar"},
			result: true,
		},
		{
			name:   "broken",
			args:   []string{"java", "-jar"},
			result: true,
		},
		{
			name:   "jboss",
			args:   []string{"java", "-jar", "/home/jon_bodner_datadoghq_com/wildfly-31.0.1.Final/jboss-modules.jar"},
			result: false,
		},
		{
			name:   "complete_jboss",
			args:   []string{"java", "-D[Standalone]", "-Djdk.serialFilter=maxbytes=10485760;maxdepth=128;maxarray=100000;maxrefs=300000", "-Xms64m", "-Xmx512m", "-XX:MetaspaceSize=96M", "-XX:MaxMetaspaceSize=256m", "-Djava.net.preferIPv4Stack=true", "-Djboss.modules.system.pkgs=org.jboss.byteman", "-Djava.awt.headless=true", "--add-exports=java.desktop/sun.awt=ALL-UNNAMED", "--add-exports=java.naming/com.sun.jndi.ldap=ALL-UNNAMED", "--add-exports=java.naming/com.sun.jndi.url.ldap=ALL-UNNAMED", "--add-exports=java.naming/com.sun.jndi.url.ldaps=ALL-UNNAMED", "--add-exports=jdk.naming.dns/com.sun.jndi.dns=ALL-UNNAMED", "--add-opens=java.base/java.lang=ALL-UNNAMED", "--add-opens=java.base/java.lang.invoke=ALL-UNNAMED", "--add-opens=java.base/java.lang.reflect=ALL-UNNAMED", "--add-opens=java.base/java.io=ALL-UNNAMED", "--add-opens=java.base/java.net=ALL-UNNAMED", "--add-opens=java.base/java.security=ALL-UNNAMED", "--add-opens=java.base/java.util=ALL-UNNAMED", "--add-opens=java.base/java.util.concurrent=ALL-UNNAMED", "--add-opens=java.management/javax.management=ALL-UNNAMED", "--add-opens=java.naming/javax.naming=ALL-UNNAMED", "-Djava.security.manager=allow", "-Dorg.jboss.boot.log.file=/home/jon_bodner_datadoghq_com/wildfly-31.0.1.Final/standalone/log/server.log", "-Dlogging.configuration=file:/home/jon_bodner_datadoghq_com/wildfly-31.0.1.Final/standalone/configuration/logging.properties", "-jar", "/home/jon_bodner_datadoghq_com/wildfly-31.0.1.Final/jboss-modules.jar", "-mp", "/home/jon_bodner_datadoghq_com/wildfly-31.0.1.Final/modules", "org.jboss.as.standalone", "-Djboss.home.dir=/home/jon_bodner_datadoghq_com/wildfly-31.0.1.Final", "-Djboss.server.base.dir=/home/jon_bodner_datadoghq_com/wildfly-31.0.1.Final/standalone"},
			result: false,
		},
		{
			name:   "complete_tomcat",
			args:   []string{"/usr/bin/java", "-Djava.util.logging.config.file=/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63/conf/logging.properties", "-Djava.util.logging.manager=org.apache.juli.ClassLoaderLogManager", "-Djdk.tls.ephemeralDHKeySize=2048", "-Djava.protocol.handler.pkgs=org.apache.catalina.webresources", "-Dorg.apache.catalina.security.SecurityListener.UMASK=0027", "-Dignore.endorsed.dirs=", "-classpath", "/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63/bin/bootstrap.jar:/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63/bin/tomcat-juli.jar", "-Dcatalina.base=/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63", "-Dcatalina.home=/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63", "-Djava.io.tmpdir=/home/jon_bodner_datadoghq_com/launcher_sample_apps/apache-tomcat-9.0.63/temp", "org.apache.catalina.startup.Bootstrap", "start"},
			result: false,
		},
		{
			name:   "DD_SERVICE through system property",
			args:   []string{"java", "-Ddd.service=my-service", "-jar", "myapp.jar"},
			result: false,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := Java{}.GenerateDDService(d.args, nil)
			if result != d.result {
				t.Error("expected", d.result, "got", result)
			}
		})
	}
}
