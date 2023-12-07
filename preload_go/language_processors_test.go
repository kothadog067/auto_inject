package preload_go

import (
	"os"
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

func TestBuildPackJava_Match(t *testing.T) {
	bpj := BuildPackJava{}
	data := []struct {
		name     string
		props    ConfigProps
		expected bool
	}{
		{
			name: "works",
			props: ConfigProps{
				Env:     "",
				Service: "",
				Version: "",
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
				Env:     "",
				Service: "",
				Version: "",
				ContainerProps: ContainerProps{
					Labels: map[string]string{},
				},
			},
			expected: false,
		},
		{
			name: "bad_json",
			props: ConfigProps{
				Env:     "",
				Service: "",
				Version: "",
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
	bpj := BuildPackJava{}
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
	n := Node{}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := n.Ignore(nil, d.env)
			if d.result != result {
				t.Errorf("expected %v, got %v", d.result, result)
			}
		})
	}
}
