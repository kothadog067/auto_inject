package preload_go

import (
	"context"
	"testing"

	"github.com/datadog/preload_go/telemetry"

	"go.uber.org/zap"

	"github.com/google/go-cmp/cmp"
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

func TestCLIEvaluator_Process(t *testing.T) {
	data := []struct {
		name   string
		pi     ProcessInfo
		pir    ProcessInfoResult
		errMsg string
	}{
		{
			name: "java_multi",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args:     []string{"java", "-javaagent:" + LibrariesInstallBase + "/java/dd-java-agent.jar", "-jar", "Foo.jar"},
					Envs: []string{
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACE_ENABLED=true",
						"DD_LOGS_INJECTION=true",
						"DD_TRACE_HEALTH_METRICS_ENABLED=true",
						"DD_TRACE_SAMPLE_RATE=1.00",
						"DD_TAGS=_dd.injection.mode:docker",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			name: "java_single",
			pi: ProcessInfo{
				FileName: "sh",
				Args:     []string{"sh", "-c", "java -jar Foo.jar"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "sh",
					Args:     []string{"sh", "-c", "java -javaagent:" + LibrariesInstallBase + "/java/dd-java-agent.jar -jar Foo.jar"},
					Envs: []string{
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACE_ENABLED=true",
						"DD_LOGS_INJECTION=true",
						"DD_TRACE_HEALTH_METRICS_ENABLED=true",
						"DD_TRACE_SAMPLE_RATE=1.00",
						"DD_TAGS=_dd.injection.mode:docker",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			name: "node",
			pi: ProcessInfo{
				FileName: "node",
				Args:     []string{"node", "index.js"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "node",
					Args:     []string{"node", "--require", LibrariesInstallBase + "/nodejs/node_modules/dd-trace/init", "index.js"},
					Envs: []string{
						"DD_RUNTIME_METRICS_ENABLED=true",
						"DD_TRACE_SAMPLE_RATE=1.00",
						"DD_TRACE_RATE_LIMIT=1",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACING_ENABLED=true",
						"DD_LOGS_INJECTION=true",
						"DD_TAGS=_dd.injection.mode:docker",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			name: "node_single",
			pi: ProcessInfo{
				FileName: "sh",
				Args:     []string{"sh", "-c", "node index.js"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "sh",
					Args:     []string{"sh", "-c", "node --require " + LibrariesInstallBase + "/nodejs/node_modules/dd-trace/init index.js"},
					Envs: []string{
						"DD_RUNTIME_METRICS_ENABLED=true",
						"DD_TRACE_SAMPLE_RATE=1.00",
						"DD_TRACE_RATE_LIMIT=1",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACING_ENABLED=true",
						"DD_LOGS_INJECTION=true",
						"DD_TAGS=_dd.injection.mode:docker",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			name: "npm_start",
			pi: ProcessInfo{
				FileName: "npm",
				Args:     []string{"npm", "start"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "npm",
					Args:     []string{"npm", "start", "--require", LibrariesInstallBase + "/nodejs/node_modules/dd-trace/init"},
					Envs: []string{
						"DD_RUNTIME_METRICS_ENABLED=true",
						"DD_TRACE_SAMPLE_RATE=1.00",
						"DD_TRACE_RATE_LIMIT=1",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACING_ENABLED=true",
						"DD_LOGS_INJECTION=true",
						"DD_TAGS=_dd.injection.mode:docker",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			name: "npm_start_single",
			pi: ProcessInfo{
				FileName: "sh",
				Args:     []string{"sh", "-c", "npm start"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "sh",
					Args:     []string{"sh", "-c", "npm start --require " + LibrariesInstallBase + "/nodejs/node_modules/dd-trace/init"},
					Envs: []string{
						"DD_RUNTIME_METRICS_ENABLED=true",
						"DD_TRACE_SAMPLE_RATE=1.00",
						"DD_TRACE_RATE_LIMIT=1",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACING_ENABLED=true",
						"DD_LOGS_INJECTION=true",
						"DD_TAGS=_dd.injection.mode:docker",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			name: "npm_run",
			pi: ProcessInfo{
				FileName: "npm",
				Args:     []string{"npm", "run", "foo"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "npm",
					Args:     []string{"npm", "run", "foo", "--require", LibrariesInstallBase + "/nodejs/node_modules/dd-trace/init"},
					Envs: []string{
						"DD_RUNTIME_METRICS_ENABLED=true",
						"DD_TRACE_SAMPLE_RATE=1.00",
						"DD_TRACE_RATE_LIMIT=1",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACING_ENABLED=true",
						"DD_LOGS_INJECTION=true",
						"DD_TAGS=_dd.injection.mode:docker",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			name: "npm_run_single",
			pi: ProcessInfo{
				FileName: "sh",
				Args:     []string{"sh", "-c", "npm run foo"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "sh",
					Args:     []string{"sh", "-c", "npm run foo --require " + LibrariesInstallBase + "/nodejs/node_modules/dd-trace/init"},
					Envs: []string{
						"DD_RUNTIME_METRICS_ENABLED=true",
						"DD_TRACE_SAMPLE_RATE=1.00",
						"DD_TRACE_RATE_LIMIT=1",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACING_ENABLED=true",
						"DD_LOGS_INJECTION=true",
						"DD_TAGS=_dd.injection.mode:docker",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			name: "npm_test",
			pi: ProcessInfo{
				FileName: "npm",
				Args:     []string{"npm", "test"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "npm",
					Args:     []string{"npm", "test"},
					Envs:     nil,
				},
				Found: false,
			},
			errMsg: "skip injection -- unable to adjust offset",
		},
		{
			name: "npm_test_single",
			pi: ProcessInfo{
				FileName: "sh",
				Args:     []string{"sh", "-c", "npm test"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "sh",
					Args:     []string{"sh", "-c", "npm test"},
					Envs:     nil,
				},
				Found: false,
			},
			errMsg: "skip injection -- unable to adjust offset",
		},
		{
			name: "npm_run_no_script",
			pi: ProcessInfo{
				FileName: "npm",
				Args:     []string{"npm", "run"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "npm",
					Args:     []string{"npm", "run"},
					Envs:     nil,
				},
				Found: false,
			},
			errMsg: "skip injection -- unable to adjust offset",
		},
		{
			name: "npm_run_no_script_single",
			pi: ProcessInfo{
				FileName: "sh",
				Args:     []string{"sh", "-c", "npm run"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "sh",
					Args:     []string{"sh", "-c", "npm run"},
					Envs:     nil,
				},
				Found: false,
			},
			errMsg: "skip injection -- unable to adjust offset",
		},
		{
			name: "npm_only",
			pi: ProcessInfo{
				FileName: "npm",
				Args:     []string{"npm"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "npm",
					Args:     []string{"npm"},
					Envs:     nil,
				},
				Found: false,
			},
			errMsg: "skip injection -- unable to adjust offset",
		},
		{
			name: "npm_only_single",
			pi: ProcessInfo{
				FileName: "sh",
				Args:     []string{"sh", "-c", "npm"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "sh",
					Args:     []string{"sh", "-c", "npm"},
					Envs:     nil,
				},
				Found: false,
			},
			errMsg: "skip injection -- unable to adjust offset",
		},
		{
			name: "dotnet",
			pi: ProcessInfo{
				FileName: "dotnet",
				Args:     []string{"dotnet", "sample"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "dotnet",
					Args:     []string{"dotnet", "sample"},
					Envs: []string{
						"DD_LOGS_INJECTION=true",
						"DD_RUNTIME_METRICS_ENABLED=true",
						"DD_TRACE_SAMPLE_RATE=1.00",
						"DD_TRACE_RATE_LIMIT=1",
						"DD_DOTNET_TRACER_HOME=" + LibrariesInstallBase + "/dotnet",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACE_ENABLED=true",
						"DD_TAGS=_dd.injection.mode:docker",
						"CORECLR_ENABLE_PROFILING=1",
						"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
						"CORECLR_PROFILER_PATH=" + LibrariesInstallBase + "/dotnet/Datadog.Trace.ClrProfiler.Native.so",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			name: "python",
			pi: ProcessInfo{
				FileName: "python3",
				Args:     []string{"python3", "app.py"},
				Envs:     nil,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "python3",
					Args:     []string{"python3", "app.py"},
					Envs: []string{
						"DD_TRACE_RATE_LIMIT=1",
						"DD_TAGS=_dd.injection.mode:docker",
						"DD_TRACE_AGENT_URL=unix:///opt/datadog/apm/inject/run/apm.socket",
						"PYTHONPATH=" + LibrariesInstallBase + "/python",
						"DD_TRACE_ENABLED=true",
						"DD_LOGS_INJECTION=true",
						"DD_RUNTIME_METRICS_ENABLED=true",
						"DD_TRACE_SAMPLE_RATE=1.00",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
	}
	// test with default cr
	cr := DefaultConfigReader{}
	logger := zap.NewNop()
	cle := NewCommandLineEvaluator(logger, "", telemetry.Docker)
	// put in placeholder install locations
	tempDir := t.TempDir()
	replacementLocations := map[string]string{}
	for k := range cle.InstallationLocations {
		replacementLocations[k] = tempDir
	}
	cle.InstallationLocations = replacementLocations
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			pir, err := cle.Process(context.Background(), ConfigProps{}, d.pi, cr)
			var errMsg string
			if err != nil {
				errMsg = err.Error()
			}
			if diff := cmp.Diff(errMsg, d.errMsg); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(pir, d.pir, cmp.Comparer(pirComparator)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

//func Test_addDotNet(t *testing.T) {
//	data := []struct {
//		name         string
//		inputArgs    []string
//		singleString bool
//		expectedArgs []string
//		expectedEnv  []string
//	}{
//		{
//			name:         "single_string",
//			inputArgs:    []string{"dotnet TodoApi.dll"},
//			singleString: true,
//			expectedArgs: []string{"dotnet TodoApi.dll"},
//			expectedEnv: []string{
//				"CORECLR_ENABLE_PROFILING=1",
//				"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
//				"CORECLR_PROFILER_PATH=" + LibrariesInstallBase + "/dotnet/Datadog.Trace.ClrProfiler.Native.so",
//				"DD_DOTNET_TRACER_HOME=" + LibrariesInstallBase + "/dotnet",
//				"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
//				"DD_TRACE_SAMPLE_RATE=1",
//			},
//		},
//		{
//			name:         "multi",
//			inputArgs:    []string{"dotnet", "TodoApi.dll"},
//			singleString: false,
//			expectedArgs: []string{"dotnet", "TodoApi.dll"},
//			expectedEnv: []string{
//				"CORECLR_ENABLE_PROFILING=1",
//				"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
//				"CORECLR_PROFILER_PATH=" + LibrariesInstallBase + "/dotnet/Datadog.Trace.ClrProfiler.Native.so",
//				"DD_DOTNET_TRACER_HOME=" + LibrariesInstallBase + "/dotnet",
//				"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
//				"DD_TRACE_SAMPLE_RATE=1",
//			},
//		},
//	}
//	for _, d := range data {
//		t.Run(d.name, func(t *testing.T) {
//			d := DotNet{}
//			cr := DefaultConfigReader{}
//			config, _ := cr.GetConfig(context.Background(), "", "")
//			d.
//				actualArgs, actualEnv := addDotNet(d.inputArgs, d.singleString)
//
//			if diff := cmp.Diff(actualArgs, d.expectedArgs); diff != "" {
//				t.Error(diff)
//			}
//			if diff := cmp.Diff(actualEnv, d.expectedEnv); diff != "" {
//				t.Error(diff)
//			}
//		})
//	}
//}
//
//func Test_addPython(t *testing.T) {
//	data := []struct {
//		name         string
//		inputArgs    []string
//		singleString bool
//		expectedArgs []string
//		expectedEnv  []string
//	}{
//		{
//			name:         "single_string",
//			inputArgs:    []string{"python foo.py"},
//			singleString: true,
//			expectedArgs: []string{"python foo.py"},
//			expectedEnv:  nil,
//		},
//		{
//			name:         "multi",
//			inputArgs:    []string{"python", "foo.py"},
//			singleString: false,
//			expectedArgs: []string{"python", "foo.py"},
//			expectedEnv:  nil,
//		},
//	}
//	for _, d := range data {
//		t.Run(d.name, func(t *testing.T) {
//			actualArgs, actualEnv := addPython(d.inputArgs, d.singleString)
//
//			if diff := cmp.Diff(actualArgs, d.expectedArgs); diff != "" {
//				t.Error(diff)
//			}
//			if diff := cmp.Diff(actualEnv, d.expectedEnv); diff != "" {
//				t.Error(diff)
//			}
//		})
//	}
//}
//
//func Test_addNode(t *testing.T) {
//	data := []struct {
//		name         string
//		inputArgs    []string
//		singleString bool
//		expectedArgs []string
//		expectedEnv  []string
//	}{
//		{
//			name:         "single_string",
//			inputArgs:    []string{"nodemon index.js"},
//			singleString: true,
//			expectedArgs: []string{"nodemon --require " + LibrariesInstallBase + "/nodejs/node_modules/dd-trace/init index.js"},
//			expectedEnv: []string{
//				"DD_TRACE_AGENT_URL=unix:" + UnixDomainSocketPath,
//				"DD_LOGS_INJECTION=true",
//				"DD_TRACE_SAMPLE_RATE=1",
//				"DD_PROFILING_ENABLED=true",
//			},
//		},
//		{
//			name:         "multi",
//			inputArgs:    []string{"nodemon", "index.js"},
//			singleString: false,
//			expectedArgs: []string{"nodemon", "--require", LibrariesInstallBase + "/nodejs/node_modules/dd-trace/init", "index.js"},
//			expectedEnv: []string{
//				"DD_TRACE_AGENT_URL=unix:" + UnixDomainSocketPath,
//				"DD_LOGS_INJECTION=true",
//				"DD_TRACE_SAMPLE_RATE=1",
//				"DD_PROFILING_ENABLED=true",
//			},
//		},
//	}
//	for _, d := range data {
//		t.Run(d.name, func(t *testing.T) {
//			actualArgs, actualEnv := addNode(d.inputArgs, d.singleString)
//
//			if diff := cmp.Diff(actualArgs, d.expectedArgs); diff != "" {
//				t.Error(diff)
//			}
//			if diff := cmp.Diff(actualEnv, d.expectedEnv); diff != "" {
//				t.Error(diff)
//			}
//		})
//	}
//}
//
//func Test_addJava(t *testing.T) {
//	data := []struct {
//		name         string
//		inputArgs    []string
//		singleString bool
//		expectedArgs []string
//		expectedEnv  []string
//	}{
//		{
//			name:         "single_string",
//			inputArgs:    []string{"java -jar Foo.jar"},
//			singleString: true,
//			expectedArgs: []string{"java -javaagent:" + LibrariesInstallBase + "/java/dd-java-agent.jar -XX:FlightRecorderOptions=stackdepth=256 -jar Foo.jar"},
//			expectedEnv: []string{
//				"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
//				"DD_LOGS_INJECTION=true",
//				"DD_TRACE_SAMPLE_RATE=1",
//				"DD_PROFILING_ENABLED=true",
//			},
//		},
//		{
//			name:         "multi",
//			inputArgs:    []string{"java", "-jar", "Foo.jar"},
//			singleString: false,
//			expectedArgs: []string{"java", "-javaagent:" + LibrariesInstallBase + "/java/dd-java-agent.jar", "-XX:FlightRecorderOptions=stackdepth=256", "-jar", "Foo.jar"},
//			expectedEnv: []string{
//				"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
//				"DD_LOGS_INJECTION=true",
//				"DD_TRACE_SAMPLE_RATE=1",
//				"DD_PROFILING_ENABLED=true",
//			},
//		},
//	}
//	for _, d := range data {
//		t.Run(d.name, func(t *testing.T) {
//			actualArgs, actualEnv := addJava(d.inputArgs, d.singleString)
//
//			if diff := cmp.Diff(actualArgs, d.expectedArgs); diff != "" {
//				t.Error(diff)
//			}
//			if diff := cmp.Diff(actualEnv, d.expectedEnv); diff != "" {
//				t.Error(diff)
//			}
//		})
//	}
//}
//
//func TestGetConfig(t *testing.T) {
//	dcr := DefaultConfigReader{}
//	data := []struct {
//		name         string
//		inputEnv     string
//		inputService string
//		input        ProcessInfo
//		expected     ProcessInfoResult
//		errMsg       string
//	}{
//		{
//			name:         "unknown",
//			inputEnv:     "",
//			inputService: "",
//			input: ProcessInfo{
//				FileName: "my_proc",
//				Args:     []string{"my_proc", "arg1", "arg2"},
//				Envs:     nil,
//			},
//			expected: ProcessInfoResult{
//				ProcessInfo: ProcessInfo{
//					FileName: "my_proc",
//					Args:     []string{"my_proc", "arg1", "arg2"},
//					Envs:     nil,
//				},
//				Found: false,
//			},
//			errMsg: "",
//		},
//		{
//			name:         "java",
//			inputEnv:     "",
//			inputService: "",
//			input: ProcessInfo{
//				FileName: "java",
//				Args:     []string{"java", "-jar", "Foo.jar"},
//				Envs:     nil,
//			},
//			expected: ProcessInfoResult{
//				ProcessInfo: ProcessInfo{
//					FileName: "java",
//					Args:     []string{"java", "-javaagent:" + LibrariesInstallBase + "/java/dd-java-agent.jar", "-XX:FlightRecorderOptions=stackdepth=256", "-jar", "Foo.jar"},
//					Envs: []string{
//						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
//						"DD_LOGS_INJECTION=true",
//						"DD_TRACE_SAMPLE_RATE=1",
//						"DD_PROFILING_ENABLED=true",
//					},
//				},
//				Found: true,
//			},
//		},
//		{
//			name:         "python",
//			inputEnv:     "",
//			inputService: "",
//			input: ProcessInfo{
//				FileName: "python",
//				Args:     []string{"python", "test.py"},
//				Envs:     nil,
//			},
//			expected: ProcessInfoResult{
//				ProcessInfo: ProcessInfo{
//					FileName: "python",
//					Args:     []string{"python", "test.py"},
//					Envs:     nil,
//				},
//				Found: true,
//			},
//		},
//		{
//			name:         "dotnet",
//			inputEnv:     "",
//			inputService: "",
//			input: ProcessInfo{
//				FileName: "dotnet",
//				Args:     []string{"dotnet", "TodoApi.dll"},
//			},
//			expected: ProcessInfoResult{
//				ProcessInfo: ProcessInfo{
//					FileName: "dotnet",
//					Args:     []string{"dotnet", "TodoApi.dll"},
//					Envs: []string{
//						"CORECLR_ENABLE_PROFILING=1",
//						"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
//						"CORECLR_PROFILER_PATH=" + LibrariesInstallBase + "/dotnet/Datadog.Trace.ClrProfiler.Native.so",
//						"DD_DOTNET_TRACER_HOME=" + LibrariesInstallBase + "/dotnet",
//						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
//						"DD_TRACE_SAMPLE_RATE=1",
//					},
//				},
//				Found: true,
//			},
//		},
//
//		{
//			name:         "node",
//			inputEnv:     "",
//			inputService: "",
//			input: ProcessInfo{
//				FileName: "node",
//				Args:     []string{"nodemon", "index.js"},
//				Envs:     []string{"FOO=BAR", "DD_PROFILING_ENABLED=true"},
//			},
//			expected: ProcessInfoResult{
//				ProcessInfo: ProcessInfo{
//					FileName: "node",
//					Args:     []string{"nodemon", "--require", LibrariesInstallBase + "/nodejs/node_modules/dd-trace/init", "index.js"},
//					Envs: []string{
//						"DD_TRACE_AGENT_URL=unix:" + UnixDomainSocketPath,
//						"DD_LOGS_INJECTION=true",
//						"DD_TRACE_SAMPLE_RATE=1",
//						"DD_PROFILING_ENABLED=true",
//						"FOO=BAR",
//					},
//				},
//				Found: true,
//			},
//		},
//		{
//			name:         "node_single_string",
//			inputEnv:     "",
//			inputService: "",
//			input: ProcessInfo{
//				FileName: "node",
//				Args:     []string{"sh", "-c", "nodemon index.js"},
//				Envs:     []string{"FOO=BAR", "DD_PROFILING_ENABLED=true"},
//			},
//			expected: ProcessInfoResult{
//				ProcessInfo: ProcessInfo{
//					FileName: "node",
//					Args:     []string{"sh", "-c", "nodemon --require " + LibrariesInstallBase + "/nodejs/node_modules/dd-trace/init index.js"},
//					Envs: []string{
//						"DD_TRACE_AGENT_URL=unix:" + UnixDomainSocketPath,
//						"DD_LOGS_INJECTION=true",
//						"DD_TRACE_SAMPLE_RATE=1",
//						"DD_PROFILING_ENABLED=true",
//						"FOO=BAR",
//					},
//				},
//				Found: true,
//			},
//		},
//	}
//	for _, d := range data {
//		t.Run(d.name, func(t *testing.T) {
//			actual, err := dcr.GetConfig(context.TODO(), d.inputEnv, d.inputService, d.input)
//
//			if diff := cmp.Diff(actual, d.expected, cmp.Comparer(func(a, e ProcessInfoResult) bool {
//				return a.Found == e.Found &&
//					a.FileName == e.FileName &&
//					reflect.DeepEqual(a.Args, e.Args) &&
//					reflect.DeepEqual(toSet(a.Envs), toSet(e.Envs))
//
//			})); diff != "" {
//				t.Error(diff)
//			}
//			var errMsg string
//			if err != nil {
//				errMsg = err.Error()
//			}
//			if diff := cmp.Diff(errMsg, d.errMsg); diff != "" {
//				t.Error(diff)
//			}
//		})
//	}
//}

func toSet[T comparable](vals []T) map[T]bool {
	out := map[T]bool{}
	for _, v := range vals {
		out[v] = true
	}
	return out
}
