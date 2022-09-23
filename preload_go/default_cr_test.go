package main

import (
	"github.com/google/go-cmp/cmp"
	"reflect"
	"testing"
)

func Test_findOffset(t *testing.T) {
	data := []struct {
		name     string
		args     []string
		expected offsetInfo
	}{
		{
			name: "nodemon",
			args: []string{"nodemon", "index.js"},
			expected: offsetInfo{
				pos:          0,
				name:         "nodemon",
				singleString: false,
			},
		},
		{
			name: "docker_nodemon",
			args: []string{"docker-entrypoint.sh", "nodemon", "index.js"},
			expected: offsetInfo{
				pos:          1,
				name:         "nodemon",
				singleString: false,
			},
		},
		{
			name: "docker_nodemon_sh_c",
			args: []string{"docker-entrypoint.sh", "/bin/sh", "-c", "nodemon index.js"},
			expected: offsetInfo{
				pos:          3,
				name:         "nodemon",
				singleString: true,
			},
		},
		{
			name: "docker_nodemon_dumbinit_sh_c",
			args: []string{"/usr/bin/dumb-init", "--", "/bin/sh", "-c", "nodemon index.js"},
			expected: offsetInfo{
				pos:          4,
				name:         "nodemon",
				singleString: true,
			},
		},
		{
			name: "docker_nodemon_dumbinit",
			args: []string{"/usr/bin/dumb-init", "--", "nodemon", "index.js"},
			expected: offsetInfo{
				pos:          2,
				name:         "nodemon",
				singleString: false,
			},
		},
		{
			name: "tomcat",
			args: []string{"/home/apache-tomcat-9.0.63/bin/catalina.sh", "run"},
			expected: offsetInfo{
				pos:          -1,
				name:         "",
				singleString: false,
			},
		},
		{
			name: "docker_init_nodemon",
			args: []string{"/sbin/docker-init", "--", "docker-entrypoint.sh", "nodemon", "index.js"},
			expected: offsetInfo{
				pos:          3,
				name:         "nodemon",
				singleString: false,
			},
		},
		{
			name: "docker_init_nodemon_path",
			args: []string{"/sbin/docker-init", "--", "docker-entrypoint.sh", "/usr/bin/nodemon", "index.js"},
			expected: offsetInfo{
				pos:          3,
				name:         "nodemon",
				singleString: false,
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			actual := findOffset(d.args)
			if diff := cmp.Diff(d.expected, actual, cmp.AllowUnexported(offsetInfo{})); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_addDotNet(t *testing.T) {
	data := []struct {
		name         string
		inputArgs    []string
		singleString bool
		expectedArgs []string
		expectedEnv  []string
	}{
		{
			name:         "single_string",
			inputArgs:    []string{"dotnet TodoApi.dll"},
			singleString: true,
			expectedArgs: []string{"dotnet TodoApi.dll"},
			expectedEnv: []string{
				"CORECLR_ENABLE_PROFILING=1",
				"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
				"CORECLR_PROFILER_PATH=/opt/datadog/Datadog.Trace.ClrProfiler.Native.so",
				"DD_DOTNET_TRACER_HOME=/opt/datadog",
				"DD_TRACE_AGENT_URL=unix:///opt/datadog/inject/apm.socket",
				"DD_TRACE_SAMPLE_RATE=1",
			},
		},
		{
			name:         "multi",
			inputArgs:    []string{"dotnet", "TodoApi.dll"},
			singleString: false,
			expectedArgs: []string{"dotnet", "TodoApi.dll"},
			expectedEnv: []string{
				"CORECLR_ENABLE_PROFILING=1",
				"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
				"CORECLR_PROFILER_PATH=/opt/datadog/Datadog.Trace.ClrProfiler.Native.so",
				"DD_DOTNET_TRACER_HOME=/opt/datadog",
				"DD_TRACE_AGENT_URL=unix:///opt/datadog/inject/apm.socket",
				"DD_TRACE_SAMPLE_RATE=1",
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			actualArgs, actualEnv := addDotNet(d.inputArgs, d.singleString)

			if diff := cmp.Diff(actualArgs, d.expectedArgs); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(actualEnv, d.expectedEnv); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_addPython(t *testing.T) {
	data := []struct {
		name         string
		inputArgs    []string
		singleString bool
		expectedArgs []string
		expectedEnv  []string
	}{
		{
			name:         "single_string",
			inputArgs:    []string{"python foo.py"},
			singleString: true,
			expectedArgs: []string{"python foo.py"},
			expectedEnv:  nil,
		},
		{
			name:         "multi",
			inputArgs:    []string{"python", "foo.py"},
			singleString: false,
			expectedArgs: []string{"python", "foo.py"},
			expectedEnv:  nil,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			actualArgs, actualEnv := addPython(d.inputArgs, d.singleString)

			if diff := cmp.Diff(actualArgs, d.expectedArgs); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(actualEnv, d.expectedEnv); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_addNode(t *testing.T) {
	data := []struct {
		name         string
		inputArgs    []string
		singleString bool
		expectedArgs []string
		expectedEnv  []string
	}{
		{
			name:         "single_string",
			inputArgs:    []string{"nodemon index.js"},
			singleString: true,
			expectedArgs: []string{"nodemon --require /opt/datadog/inject/node_modules/dd-trace/init index.js"},
			expectedEnv: []string{
				"DD_TRACE_AGENT_URL=unix:/opt/datadog/inject/apm.socket",
				"DD_LOGS_INJECTION=true",
				"DD_TRACE_SAMPLE_RATE=1",
				"DD_PROFILING_ENABLED=true",
			},
		},
		{
			name:         "multi",
			inputArgs:    []string{"nodemon", "index.js"},
			singleString: false,
			expectedArgs: []string{"nodemon", "--require", "/opt/datadog/inject/node_modules/dd-trace/init", "index.js"},
			expectedEnv: []string{
				"DD_TRACE_AGENT_URL=unix:/opt/datadog/inject/apm.socket",
				"DD_LOGS_INJECTION=true",
				"DD_TRACE_SAMPLE_RATE=1",
				"DD_PROFILING_ENABLED=true",
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			actualArgs, actualEnv := addNode(d.inputArgs, d.singleString)

			if diff := cmp.Diff(actualArgs, d.expectedArgs); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(actualEnv, d.expectedEnv); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_addJava(t *testing.T) {
	data := []struct {
		name         string
		inputArgs    []string
		singleString bool
		expectedArgs []string
		expectedEnv  []string
	}{
		{
			name:         "single_string",
			inputArgs:    []string{"java -jar Foo.jar"},
			singleString: true,
			expectedArgs: []string{"java -javaagent:/opt/datadog/inject/dd-java-agent.jar -XX:FlightRecorderOptions=stackdepth=256 -jar Foo.jar"},
			expectedEnv: []string{
				"DD_TRACE_AGENT_URL=unix:///opt/datadog/inject/apm.socket",
				"DD_LOGS_INJECTION=true",
				"DD_TRACE_SAMPLE_RATE=1",
				"DD_PROFILING_ENABLED=true",
			},
		},
		{
			name:         "multi",
			inputArgs:    []string{"java", "-jar", "Foo.jar"},
			singleString: false,
			expectedArgs: []string{"java", "-javaagent:/opt/datadog/inject/dd-java-agent.jar", "-XX:FlightRecorderOptions=stackdepth=256", "-jar", "Foo.jar"},
			expectedEnv: []string{
				"DD_TRACE_AGENT_URL=unix:///opt/datadog/inject/apm.socket",
				"DD_LOGS_INJECTION=true",
				"DD_TRACE_SAMPLE_RATE=1",
				"DD_PROFILING_ENABLED=true",
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			actualArgs, actualEnv := addJava(d.inputArgs, d.singleString)

			if diff := cmp.Diff(actualArgs, d.expectedArgs); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(actualEnv, d.expectedEnv); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestGetConfig(t *testing.T) {
	dcr := DefaultConfigReader{}
	data := []struct {
		name        string
		inputString string
		input       ProcessInfo
		expected    ProcessInfoResult
		errMsg      string
	}{
		{
			name:        "unknown",
			inputString: "",
			input: ProcessInfo{
				FileName: "my_proc",
				Args:     []string{"my_proc", "arg1", "arg2"},
				Envs:     nil,
			},
			expected: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "my_proc",
					Args:     []string{"my_proc", "arg1", "arg2"},
					Envs:     nil,
				},
				Found: false,
			},
			errMsg: "",
		},
		{
			name:        "java",
			inputString: "",
			input: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     nil,
			},
			expected: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args:     []string{"java", "-javaagent:/opt/datadog/inject/dd-java-agent.jar", "-XX:FlightRecorderOptions=stackdepth=256", "-jar", "Foo.jar"},
					Envs: []string{
						"DD_TRACE_AGENT_URL=unix:///opt/datadog/inject/apm.socket",
						"DD_LOGS_INJECTION=true",
						"DD_TRACE_SAMPLE_RATE=1",
						"DD_PROFILING_ENABLED=true",
					},
				},
				Found: true,
			},
		},
		{
			name:        "python",
			inputString: "",
			input: ProcessInfo{
				FileName: "python",
				Args:     []string{"python", "test.py"},
				Envs:     nil,
			},
			expected: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "python",
					Args:     []string{"python", "test.py"},
					Envs:     nil,
				},
				Found: true,
			},
		},
		{
			name:        "dotnet",
			inputString: "",
			input: ProcessInfo{
				FileName: "dotnet",
				Args:     []string{"dotnet", "TodoApi.dll"},
			},
			expected: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "dotnet",
					Args:     []string{"dotnet", "TodoApi.dll"},
					Envs: []string{
						"CORECLR_ENABLE_PROFILING=1",
						"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
						"CORECLR_PROFILER_PATH=/opt/datadog/Datadog.Trace.ClrProfiler.Native.so",
						"DD_DOTNET_TRACER_HOME=/opt/datadog",
						"DD_TRACE_AGENT_URL=unix:///opt/datadog/inject/apm.socket",
						"DD_TRACE_SAMPLE_RATE=1",
					},
				},
				Found: true,
			},
		},

		{
			name:        "node",
			inputString: "",
			input: ProcessInfo{
				FileName: "node",
				Args:     []string{"nodemon", "index.js"},
				Envs:     []string{"FOO=BAR", "DD_PROFILING_ENABLED=true"},
			},
			expected: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "node",
					Args:     []string{"nodemon", "--require", "/opt/datadog/inject/node_modules/dd-trace/init", "index.js"},
					Envs: []string{
						"DD_TRACE_AGENT_URL=unix:/opt/datadog/inject/apm.socket",
						"DD_LOGS_INJECTION=true",
						"DD_TRACE_SAMPLE_RATE=1",
						"DD_PROFILING_ENABLED=true",
						"FOO=BAR",
					},
				},
				Found: true,
			},
		},
		{
			name:        "node_single_string",
			inputString: "",
			input: ProcessInfo{
				FileName: "node",
				Args:     []string{"sh", "-c", "nodemon index.js"},
				Envs:     []string{"FOO=BAR", "DD_PROFILING_ENABLED=true"},
			},
			expected: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "node",
					Args:     []string{"sh", "-c", "nodemon --require /opt/datadog/inject/node_modules/dd-trace/init index.js"},
					Envs: []string{
						"DD_TRACE_AGENT_URL=unix:/opt/datadog/inject/apm.socket",
						"DD_LOGS_INJECTION=true",
						"DD_TRACE_SAMPLE_RATE=1",
						"DD_PROFILING_ENABLED=true",
						"FOO=BAR",
					},
				},
				Found: true,
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			actual, err := dcr.GetConfig(d.inputString, d.input)

			if diff := cmp.Diff(actual, d.expected, cmp.Comparer(func(a, e ProcessInfoResult) bool {
				return a.Found == e.Found &&
					a.FileName == e.FileName &&
					reflect.DeepEqual(a.Args, e.Args) &&
					reflect.DeepEqual(toSet(a.Envs), toSet(e.Envs))

			})); diff != "" {
				t.Error(diff)
			}
			var errMsg string
			if err != nil {
				errMsg = err.Error()
			}
			if diff := cmp.Diff(errMsg, d.errMsg); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func toSet[T comparable](vals []T) map[T]bool {
	out := map[T]bool{}
	for _, v := range vals {
		out[v] = true
	}
	return out
}
