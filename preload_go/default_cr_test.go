package preload_go

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/telemetry"

	"github.com/google/go-cmp/cmp"
)

func TestCLIEvaluator_Process(t *testing.T) {
	tempDir := t.TempDir()
	ic := InjectConfig{
		TelemetryURL:       "",
		ImmediateTelemetry: true,
		Platform:           telemetry.Docker,
		IgnoredArguments:   IgnoredArguments{},
		DebRpmPackagePath:  tempDir,
	}
	// create directories for the libraries
	for _, lang := range []string{"java", "python", "ruby", "nodejs", "dotnet"} {
		_ = os.MkdirAll(filepath.Join(tempDir, lang), 0755)
		if lang == "dotnet" {
			// Write version file
			_ = os.WriteFile(filepath.Join(tempDir, lang, "version"), []byte("2.53.0"), 0644)
		}
	}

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
					Args:     []string{"java", "-jar", "Foo.jar"},
				},
				EnvsToUpdate: []EnvVar{
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_HEALTH_METRICS_ENABLED", Value: "true"},
					{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
					{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:" + tempDir + "/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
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
					Args:     []string{"sh", "-c", "java -jar Foo.jar"},
					Envs:     nil,
				},
				Found: false,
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
					Args:     []string{"node", "index.js"},
				},
				EnvsToUpdate: []EnvVar{
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_RUNTIME_METRICS_ENABLED", Value: "true"},
					{Key: "DD_TRACING_ENABLED", Value: "true"},
					{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
					{Key: "NODE_OPTIONS", Value: "--require " + tempDir + "/nodejs/node_modules/dd-trace/init"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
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
					Args:     []string{"sh", "-c", "node index.js"},
					Envs:     nil,
				},
				Found: false,
			},
			errMsg: "",
		},
		{
			name: "dotnet",
			pi: ProcessInfo{
				FileName: "dotnet",
				Args:     []string{"dotnet", "sample"},
				Envs:     nil,
				FindFile: findFile,
				Libc:     "musl",
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "dotnet",
					Args:     []string{"dotnet", "sample"},
				},
				EnvsToUpdate: []EnvVar{
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_RUNTIME_METRICS_ENABLED", Value: "true"},
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
					{Key: "DD_DOTNET_TRACER_HOME", Value: tempDir + "/dotnet"},
					{Key: "CORECLR_ENABLE_PROFILING", Value: "1"},
					{Key: "CORECLR_PROFILER", Value: "{846F5F1C-F9AE-4B07-969E-05C26BC060D8}"},
					{Key: "CORECLR_PROFILER_PATH", Value: tempDir + "/dotnet/Datadog.Trace.ClrProfiler.Native.so"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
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
				},
				Found: true,
				EnvsToUpdate: []EnvVar{
					{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
					{Key: "PYTHONPATH", Value: tempDir + "/python"},
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_RUNTIME_METRICS_ENABLED", Value: "true"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
				},
			},
			errMsg: "",
		},
	}
	// test with default cr
	cfg, _ := DefaultConfigReader{}.GetConfig(context.Background(), ConfigProps{})
	cle := NewCommandLineEvaluator(zap.NewNop(), ic)

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			pir, err := cle.Process(context.Background(), ConfigProps{}, d.pi, cfg)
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
