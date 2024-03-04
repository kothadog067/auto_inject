package preload_go

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/datadog/preload_go/telemetry"

	"go.uber.org/zap"

	"github.com/google/go-cmp/cmp"
)

func TestUSM_FindEnvAndService(t *testing.T) {
	logger := zap.NewNop()
	data := []struct {
		name  string
		u     USMConfigPropsFinder
		pi    ProcessInfo
		props ConfigProps
	}{
		{
			name:  "empty",
			u:     USMConfigPropsFinder{Logger: logger},
			pi:    ProcessInfo{},
			props: ConfigProps{},
		},
		{
			name: "populated",
			u: USMConfigPropsFinder{
				Logger: logger,
				Env:    "prod",
			},
			pi: ProcessInfo{
				Envs: []string{"DD_SERVICE=my_service", "DD_VERSION=1.0"},
			},
			props: ConfigProps{
				Env:     "prod",
				Service: "my_service",
				Version: "1.0",
			},
		},
		{
			name: "populated_env_both",
			u: USMConfigPropsFinder{
				Logger: logger,
				Env:    "prod",
			},
			pi: ProcessInfo{
				Envs: []string{"DD_ENV=dev", "DD_SERVICE=my_service", "DD_VERSION=1.0"},
			},
			props: ConfigProps{
				Env:     "dev",
				Service: "my_service",
				Version: "1.0",
			},
		},
		{
			name: "populated_and_cli",
			u: USMConfigPropsFinder{
				Logger: logger,
				Env:    "prod",
			},
			pi: ProcessInfo{
				FileName: "/usr/bin/sudo",
				Args:     []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
				Envs:     []string{"DD_SERVICE=my_service", "DD_VERSION=1.0"},
			},
			props: ConfigProps{
				Env:     "prod",
				Service: "my_service",
				Version: "1.0",
				ProcessProps: ProcessProps{
					Path: "/usr/bin/sudo",
					Args: []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
				},
			},
		},
		{
			name: "unpopulated_and_cli",
			u: USMConfigPropsFinder{
				Logger: logger,
			},
			pi: ProcessInfo{
				FileName: "/usr/bin/sudo",
				Args:     []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
			},
			props: ConfigProps{
				Service: "myApp",
				ProcessProps: ProcessProps{
					Path: "/usr/bin/sudo",
					Args: []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
				},
				ServiceNameGenerated: true,
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			props, err := d.u.FindEnvAndService(d.pi)
			if err != nil {
				t.Fatal("unexpected error", err)
			}
			if diff := cmp.Diff(props, d.props); diff != "" {
				t.Error(diff)
			}
		})
	}
}

type TestConfigReader struct {
	getConfig func(props ConfigProps) (Config, error)
}

func (tcr TestConfigReader) GetConfig(ctx context.Context, props ConfigProps) (Config, error) {
	return tcr.getConfig(props)
}

func TestProcessor_Parser(t *testing.T) {
	logger := zap.NewNop()
	cle := NewCommandLineEvaluator(logger, "", telemetry.Docker, IgnoredArguments{})
	// set up placeholder installation locations for testing
	// put in placeholder install locations
	tempDir := t.TempDir()
	replacementLocations := map[string]string{}
	for k := range cle.InstallationLocations {
		replacementLocations[k] = tempDir
	}
	cle.InstallationLocations = replacementLocations
	p := Processor{ConfigReader: TestConfigReader{}, Logger: logger, CLE: cle,
		ConfigPropsFinder: USMConfigPropsFinder{
			Logger: logger,
		},
	}
	data := []struct {
		testName string
		f        func(props ConfigProps) (Config, error)
		pi       ProcessInfo
		pir      ProcessInfoResult
		errMsg   string
	}{
		{
			testName: "unmanaged_service",
			f: func(props ConfigProps) (Config, error) {
				return Config{}, nil
			},
			pi:     ProcessInfo{FileName: "tfunc", Args: []string{"a", "b"}, Envs: []string{"x=y"}},
			pir:    ProcessInfoResult{ProcessInfo: ProcessInfo{FileName: "tfunc", Args: []string{"a", "b"}, Envs: []string{"x=y"}}, Found: false},
			errMsg: "",
		},
		{
			testName: "config_error",
			f: func(props ConfigProps) (Config, error) {
				return Config{}, errors.New("error")
			},
			pi:     ProcessInfo{FileName: "tfunc", Args: []string{"a", "b"}, Envs: []string{"x=y"}},
			pir:    ProcessInfoResult{},
			errMsg: "error loading config: error",
		},
		{
			testName: "unknown_language",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					ServiceLanguage: "rust",
				}, nil
			},
			pi:     ProcessInfo{FileName: "tfunc", Args: []string{"a", "b"}, Envs: []string{"x=y"}},
			pir:    ProcessInfoResult{},
			errMsg: "unknown language rust",
		},
		{
			testName: "java",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "java",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args: []string{
						"java", "-jar", "Foo.jar",
					},
					Envs: []string{
						"FOO=BAR",
						"DD_LOGS_INJECTION=true",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACE_ENABLED=true",
						"DD_TAGS=_dd.injection.mode:docker",
						"DD_SERVICE=Foo",
						"JAVA_TOOL_OPTIONS=-javaagent:" + LibrariesInstallBase + "/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
						"DD_INJECTION_ENABLED=tracer,service_name",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			testName: "java_javaagent_set",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "java",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-javaagent:/lib/dd/dd-java-agent.jar", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language java",
		},
		{
			testName: "java_javaagent_JAVA_TOOL_OPTIONS_set",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "java",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JAVA_TOOL_OPTIONS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language java",
		},
		{
			testName: "java_JAVA_TOOL_OPTIONS_set",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "java",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JAVA_TOOL_OPTIONS=-Xmx1024m"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args: []string{
						"java", "-jar", "Foo.jar",
					},
					Envs: []string{
						"FOO=BAR",
						"DD_LOGS_INJECTION=true",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACE_ENABLED=true",
						"DD_TAGS=_dd.injection.mode:docker",
						"DD_SERVICE=Foo",
						"JAVA_TOOL_OPTIONS=-javaagent:" + LibrariesInstallBase + "/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -Xmx1024m",
						"DD_INJECTION_ENABLED=tracer,service_name",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			testName: "java_javaagent_set",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "java",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-javaagent:/lib/dd/dd-java-agent.jar", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language java",
		},
		{
			testName: "java_javaagent_JAVA_TOOL_OPTIONS_set",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "java",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JAVA_TOOL_OPTIONS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language java",
		},
		{
			testName: "java_javaagent__JAVA_OPTIONS_set",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "java",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "_JAVA_OPTIONS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language java",
		},
		{
			testName: "java_javaagent_JDK_JAVA_OPTIONS_set",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "java",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JDK_JAVA_OPTIONS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language java",
		},
		{
			testName: "java_javaagent_JAVA_OPTIONS_set",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "java",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JAVA_OPTIONS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language java",
		},
		{
			testName: "java_javaagent_CATALINA_OPTS_set",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "java",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "CATALINA_OPTS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language java",
		},
		{
			testName: "java_javaagent_JDPA_OPTS_set",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "java",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JDPA_OPTS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language java",
		},
		{
			testName: "java_JAVA_TOOL_OPTIONS_set",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "java",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JAVA_TOOL_OPTIONS=-Xmx1024m"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args: []string{
						"java", "-jar", "Foo.jar",
					},
					Envs: []string{
						"FOO=BAR",
						"DD_LOGS_INJECTION=true",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACE_ENABLED=true",
						"DD_TAGS=_dd.injection.mode:docker",
						"DD_SERVICE=Foo",
						"JAVA_TOOL_OPTIONS=-javaagent:" + LibrariesInstallBase + "/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -Xmx1024m",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			testName: "node",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Version:        1,
					Tracing:        MakePointer(true),
					LogInjection:   MakePointer(true),
					HealthMetrics:  MakePointer(true),
					RuntimeMetrics: MakePointer(true),
				}, nil
			},
			pi: ProcessInfo{
				FileName: "/usr/local/bin/node",
				Args:     []string{"/usr/local/bin/node", "--require", "@something/customer-boot/bootstrap", "server.js"},
				Envs:     []string{"DD_SERVICE=bank-login-app"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "/usr/local/bin/node",
					Args: []string{
						"/usr/local/bin/node", "--require", "@something/customer-boot/bootstrap", "server.js",
					},
					Envs: []string{
						"DD_LOGS_INJECTION=true",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACING_ENABLED=true",
						"DD_TAGS=_dd.injection.mode:docker",
						"DD_RUNTIME_METRICS_ENABLED=true",
						"DD_SERVICE=bank-login-app",
						"NODE_OPTIONS=--require /opt/datadog/apm/library/nodejs/node_modules/dd-trace/init",
						"DD_INJECTION_ENABLED=tracer",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			testName: "node_node_options",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Version:        1,
					Tracing:        MakePointer(true),
					LogInjection:   MakePointer(true),
					HealthMetrics:  MakePointer(true),
					RuntimeMetrics: MakePointer(true),
				}, nil
			},
			pi: ProcessInfo{
				FileName: "/usr/local/bin/node",
				Args:     []string{"/usr/local/bin/node", "--require", "@something/customer-boot/bootstrap", "server.js"},
				Envs:     []string{"DD_SERVICE=bank-login-app", "NODE_OPTIONS=--require another/thing"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "/usr/local/bin/node",
					Args: []string{
						"/usr/local/bin/node", "--require", "@something/customer-boot/bootstrap", "server.js",
					},
					Envs: []string{
						"DD_LOGS_INJECTION=true",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACING_ENABLED=true",
						"DD_TAGS=_dd.injection.mode:docker",
						"DD_RUNTIME_METRICS_ENABLED=true",
						"DD_SERVICE=bank-login-app",
						"NODE_OPTIONS=--require /opt/datadog/apm/library/nodejs/node_modules/dd-trace/init --require another/thing",
						"DD_INJECTION_ENABLED=tracer",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			testName: "docker_build_dotnet",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Version:        1,
					Tracing:        MakePointer(true),
					LogInjection:   MakePointer(true),
					HealthMetrics:  MakePointer(true),
					RuntimeMetrics: MakePointer(true),
				}, nil
			},
			pi: ProcessInfo{
				FileName: "/usr/bin/docker",
				Args:     []string{"/usr/bin/docker", "docker", "compose", "up", "dotnet"},
				Envs:     []string{},
				FindFile: stubFindFile,
			},
			errMsg: "skipping due to ignore rules for language dotnet",
		},
		{
			testName: "java_ust_set",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "java",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
					//ProfilingEnabled: true,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "DD_ENV=dev", "DD_SERVICE=my-service", "DD_VERSION=1.0"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args: []string{
						"java", "-jar", "Foo.jar",
					},
					Envs: []string{
						"FOO=BAR",
						"DD_ENV=dev",
						"DD_SERVICE=my-service",
						"DD_VERSION=1.0",
						"DD_LOGS_INJECTION=true",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TRACE_ENABLED=true",
						"DD_TAGS=_dd.injection.mode:docker",
						"JAVA_TOOL_OPTIONS=-javaagent:" + LibrariesInstallBase + "/java/dd-java-agent.jar -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log",
						"DD_INJECTION_ENABLED=tracer",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			testName: "java_version",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-version"},
				Envs:     []string{"FOO=BAR", "DD_ENV=dev", "DD_SERVICE=my-service", "DD_VERSION=1.0"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language java",
		},
		{
			testName: "dotnet_undetected",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "dotnet",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
					//ProfilingEnabled: true,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "myproc",
				Args:     []string{"myproc"},
				Envs: []string{
					"FOO=BAR",
				},
				FindFile: findFile,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "myproc",
					Args: []string{
						"myproc",
					},
					Envs: []string{
						"FOO=BAR",
						"DD_TRACE_ENABLED=true",
						"DD_LOGS_INJECTION=true",
						"DD_DOTNET_TRACER_HOME=" + LibrariesInstallBase + "/dotnet",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TAGS=_dd.injection.mode:docker",
						"CORECLR_ENABLE_PROFILING=1",
						"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
						"CORECLR_PROFILER_PATH=" + LibrariesInstallBase + "/dotnet/Datadog.Trace.ClrProfiler.Native.so",
						"DD_SERVICE=myproc",
						"DD_INJECTION_ENABLED=tracer,service_name",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			testName: "dotnet",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "dotnet",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
					//ProfilingEnabled: true,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "dotnet",
				Args:     []string{"dotnet", "myproc.dll"},
				Envs: []string{
					"FOO=BAR",
				},
				FindFile: stubFindFile,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "dotnet",
					Args:     []string{"dotnet", "myproc.dll"},
					Envs: []string{
						"FOO=BAR",
						"DD_TRACE_ENABLED=true",
						"DD_LOGS_INJECTION=true",
						"DD_DOTNET_TRACER_HOME=" + LibrariesInstallBase + "/dotnet",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TAGS=_dd.injection.mode:docker",
						"CORECLR_ENABLE_PROFILING=1",
						"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
						"CORECLR_PROFILER_PATH=" + LibrariesInstallBase + "/dotnet/Datadog.Trace.ClrProfiler.Native.so",
						"DD_SERVICE=dotnet",
						"DD_INJECTION_ENABLED=tracer,service_name",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			testName: "dotnet",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "dotnet",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
					//ProfilingEnabled: true,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "dotnet",
				Args:     []string{"dotnet", "myproc.dll"},
				Envs: []string{
					"FOO=BAR",
				},
				FindFile: stubFindFile,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "dotnet",
					Args:     []string{"dotnet", "myproc.dll"},
					Envs: []string{
						"FOO=BAR",
						"DD_TRACE_ENABLED=true",
						"DD_LOGS_INJECTION=true",
						"DD_DOTNET_TRACER_HOME=" + LibrariesInstallBase + "/dotnet",
						"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
						"DD_TAGS=_dd.injection.mode:docker",
						"CORECLR_ENABLE_PROFILING=1",
						"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
						"CORECLR_PROFILER_PATH=" + LibrariesInstallBase + "/dotnet/Datadog.Trace.ClrProfiler.Native.so",
						"DD_SERVICE=dotnet",
					},
				},
				Found: true,
			},
			errMsg: "",
		},
		{
			testName: "dotnet_already_instrumented",
			f: func(props ConfigProps) (Config, error) {
				return Config{
					Tracing:             MakePointer(true),
					ServiceLanguage:     "dotnet",
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
					//ProfilingEnabled: true,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "dotnet",
				Args:     []string{"dotnet", "myproc.dll"},
				Envs: []string{
					"FOO=BAR",
					"CORECLR_ENABLE_PROFILING=1",
					"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
					"CORECLR_PROFILER_PATH=/opt/datadog/Datadog.Trace.ClrProfiler.Native.so",
					"DD_DOTNET_TRACER_HOME=/opt/datadog",
				},
				FindFile: stubFindFile,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language dotnet",
		},
	}
	for _, d := range data {
		t.Run(d.testName, func(t *testing.T) {
			p.ConfigReader = TestConfigReader{d.f}
			result, err := p.Parser(context.Background(), d.pi)
			var errMsg string
			if err != nil {
				errMsg = err.Error()
			}
			if diff := cmp.Diff(result, d.pir, cmp.Comparer(pirComparator)); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(errMsg, d.errMsg); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func pirComparator(a ProcessInfoResult, b ProcessInfoResult) bool {
	// take care of the easy stuff
	if !reflect.DeepEqual(a.Args, b.Args) || a.FileName != b.FileName || a.Found != b.Found {
		return false
	}
	// compare env (add all to set, then remove all from set)
	am := map[string]bool{}
	for _, v := range a.Envs {
		am[v] = true
	}
	bm := map[string]bool{}
	for _, v := range b.Envs {
		bm[v] = true
	}
	return reflect.DeepEqual(am, bm)
}

func TestProcessInfo_FileReader(t *testing.T) {
	data := []struct {
		name string
		pi   ProcessInfo
		ok   bool
	}{
		{
			name: "basic",
			pi: ProcessInfo{
				FileName: "gunicorn",
				Args:     nil,
				Envs:     []string{"PATH=./testdata/match:./testdata/dev"},
			},
			ok: true,
		},
		{
			name: "swap_path_basic",
			pi: ProcessInfo{
				FileName: "gunicorn",
				Args:     nil,
				Envs:     []string{"PATH=./testdata/dev:./testdata/match"},
			},
			ok: true,
		},
		{
			name: "not_present",
			pi: ProcessInfo{
				FileName: "not_present",
				Args:     nil,
				Envs:     []string{"PATH=./testdata/dev:./testdata/match"},
			},
			ok: false,
		},
		{
			name: "not_present_absolute",
			pi: ProcessInfo{
				FileName: "/not_present",
				Args:     nil,
				Envs:     []string{"PATH=./testdata/dev:./testdata/match"},
			},
			ok: false,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			f, ok := d.pi.FileReader()
			if ok != d.ok {
				t.Errorf("expected %v, got %v", d.ok, ok)
			}
			if f != nil {
				f.Close()
			}
		})
	}
}
