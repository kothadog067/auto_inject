package preload_go

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/hashicorp/go-version"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/datadog/preload_go/telemetry"

	"github.com/google/go-cmp/cmp"
)

func Test_updateEnvs(t *testing.T) {
	data := []struct {
		name       string
		oldEnvs    []string
		newEnvs    []string
		resultEnvs []string
	}{
		{
			name:       "empty",
			oldEnvs:    []string{},
			newEnvs:    []string{},
			resultEnvs: []string{},
		},
		{
			name:       "add",
			oldEnvs:    []string{},
			newEnvs:    []string{"PYTHONPATH=1234"},
			resultEnvs: []string{"PYTHONPATH=1234"},
		},
		{
			name:       "replace single var",
			oldEnvs:    []string{"FOO=BAR"},
			newEnvs:    []string{"FOO=BAZ"},
			resultEnvs: []string{"FOO=BAZ"},
		},
		{
			name:       "replace two with same",
			oldEnvs:    []string{"FOO=BAR", "ABC=123"},
			newEnvs:    []string{"FOO=BAR", "ABC=456"},
			resultEnvs: []string{"FOO=BAR", "ABC=456"},
		},
		{
			name:       "replace duplicate",
			oldEnvs:    []string{"FOO=BAR", "ABC=123", "FOO=BAR", "FOO=BAR"},
			newEnvs:    []string{"FOO=BAZ"},
			resultEnvs: []string{"FOO=BAZ", "ABC=123", "FOO=BAZ", "FOO=BAZ"},
		},
		{
			name:       "replace and new",
			oldEnvs:    []string{"FOO=BAR", "FOO=BAR"},
			newEnvs:    []string{"FOO=BAZ", "ABC=123"},
			resultEnvs: []string{"FOO=BAZ", "FOO=BAZ", "ABC=123"},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := UpdateEnvs(d.oldEnvs, d.newEnvs)
			if diff := cmp.Diff(result, d.resultEnvs); diff != "" {
				t.Error(diff)
			}
		})
	}
}

type TestTelemetryClient struct {
	Ti   telemetry.TelemetryInfo
	Name string
	Val  float64
	Tags []string
}

func (ttc *TestTelemetryClient) Incr(ti telemetry.TelemetryInfo, name string, val float64, tags []string) {
	ttc.Ti = ti
	ttc.Name = name
	ttc.Val = val
	ttc.Tags = tags
}

func (ttc *TestTelemetryClient) Flush(ctx context.Context) error {
	return nil
}

type TestLangProcessor struct {
	IgnoreType           IgnoreType
	MatchFlag            bool
	Location             string
	LanguageSupportError bool
}

var (
	ErrTLP = errors.New("error")
)

func (t TestLangProcessor) LanguageSupport(pi ProcessInfo) ([]string, error) {
	if t.LanguageSupportError {
		return nil, ErrTLP
	}
	return []string{"enable=true"}, nil
}

func (t TestLangProcessor) Name() string {
	return "test"
}

func (t TestLangProcessor) Match(_ string) bool {
	return t.MatchFlag
}

func (t TestLangProcessor) InstallationLocation() string {
	return t.Location
}

func (t TestLangProcessor) Version() string {
	return ""
}

func (t TestLangProcessor) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments) IgnoreType {
	return t.IgnoreType
}

func TestCommandLineEvaluatorProcess(t *testing.T) {
	data := []struct {
		name       string
		processors []LangProcessor
		pi         ProcessInfo
		config     LibraryConfig
		err        error
		pir        ProcessInfoResult
		ttc        TestTelemetryClient
	}{
		{
			name: "success",
			processors: []LangProcessor{
				TestLangProcessor{
					IgnoreType: IgnoreTypeNone,
					MatchFlag:  true,
					Location:   t.TempDir(),
				},
			},
			err: nil,
			pir: ProcessInfoResult{
				Found: true,
				EnvsToUpdate: []EnvVar{
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
					{Key: "DD_TAGS", Value: "_dd.injection.mode:"},
					{Key: "enable", Value: "true"},
					{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
				},
			},
			ttc: TestTelemetryClient{
				Ti: telemetry.TelemetryInfo{
					Ti: telemetry.TracerInfo{
						Language: "test",
					},
				},
				Name: "inject.success",
				Val:  1,
				Tags: nil,
			},
		},
		{
			name: "missing_language",
			processors: []LangProcessor{
				TestLangProcessor{
					IgnoreType: IgnoreTypeNone,
					MatchFlag:  true,
					Location:   "not_installed",
				},
			},
			err: MissingLanguageError{Language: "test"},
			pir: ProcessInfoResult{
				Found:        false,
				EnvsToUpdate: nil,
			},
			ttc: TestTelemetryClient{
				Ti: telemetry.TelemetryInfo{
					Ti: telemetry.TracerInfo{
						Language: "test",
					},
				},
				Name: "inject.skip",
				Val:  1,
				Tags: []string{"reason:library_not_installed"},
			},
		},
		{
			name: "lang_support_error",
			processors: []LangProcessor{
				TestLangProcessor{
					IgnoreType:           IgnoreTypeNone,
					MatchFlag:            true,
					Location:             t.TempDir(),
					LanguageSupportError: true,
				},
			},
			err: LanguageSupportError{Reason: ErrTLP},
			pir: ProcessInfoResult{
				Found:        false,
				EnvsToUpdate: nil,
			},
			ttc: TestTelemetryClient{
				Ti: telemetry.TelemetryInfo{
					Ti: telemetry.TracerInfo{
						Language: "test",
					},
				},
				Name: "inject.error",
				Val:  1,
				Tags: []string{"reason:error_language_support_error"},
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			tc := TestTelemetryClient{}
			cle := CommandLineEvaluator{
				Logger:           zap.NewNop(),
				LangInterpretors: d.processors,
				IC: InjectConfig{
					ImmediateTelemetry: true,
				},
				tc: &tc,
			}
			pir, err := cle.Process(context.Background(), d.pi, d.config)
			if !errors.Is(err, d.err) {
				t.Errorf("expected `%v`, got `%v`", d.err, err)
			}
			assert.ElementsMatch(t, d.pir.EnvsToUpdate, pir.EnvsToUpdate)
		})
	}
}

func TestMergeTags(t *testing.T) {
	testCases := []struct {
		name     string
		tagsA    string
		tagsB    string
		expected string
	}{
		{
			name:     "concat tagsA, tagsB",
			tagsA:    "a:1,tag2",
			tagsB:    "b:3,c:4",
			expected: "a:1,tag2,b:3,c:4",
		},
		{
			name:     "tagsA is empty",
			tagsA:    "",
			tagsB:    "b:3,c:4",
			expected: "b:3,c:4",
		},
		{
			name:     "tagsB is empty",
			tagsA:    "a:1,tag2",
			tagsB:    "",
			expected: "a:1,tag2",
		},
		{
			name:     "tagsB has duplicate tags",
			tagsA:    "tag1,tag2,tag3",
			tagsB:    "tag3,tag1,tag4",
			expected: "tag1,tag2,tag3,tag4",
		},
		{
			name:     "tagsB is a subset of tagsA",
			tagsA:    "tag1,tag2,tag3",
			tagsB:    "tag2",
			expected: "tag1,tag2,tag3",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := mergeTags(tc.tagsA, tc.tagsB)
			if result != tc.expected {
				t.Errorf("expected: %s, got: %s", tc.expected, result)
			}
		})
	}
}

func TestProcessor_Node(t *testing.T) {
	logger := zap.NewNop()
	tempDir := t.TempDir()
	resolvedTempDir, err := filepath.EvalSymlinks(tempDir)
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(resolvedTempDir, "datadog-apm-library-js", "experiment", "node_modules", "dd-trace", "init.js"), 0755))

	ic := InjectConfig{
		ImmediateTelemetry:   true,
		Platform:             PlatformDocker,
		IgnoredArguments:     IgnoredArguments{},
		InstallerPackagePath: resolvedTempDir,
	}
	cle := NewCommandLineEvaluator(logger, ic, CmdlineLanguage{Language: "nodejs"})
	data := []struct {
		testName   string
		pi         ProcessInfo
		resultEnvs []EnvVar
		errMsg     string
	}{
		{
			testName: "node",
			pi: ProcessInfo{
				FileName:        "/usr/local/bin/node",
				Args:            []string{"/usr/local/bin/node", "--require", "@something/customer-boot/bootstrap", "server.js"},
				Envs:            []string{"DD_SERVICE=bank-login-app"},
				CmdlineLanguage: CmdlineLanguage{Language: "nodejs"},
			},
			resultEnvs: []EnvVar{
				{Key: "NODE_OPTIONS", Value: "--require " + ic.InstallerPackagePath + "/datadog-apm-library-js/experiment/node_modules/dd-trace/init.js"},
				{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
				{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
				{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
			},
		},
		{
			testName: "node_node_options",
			pi: ProcessInfo{
				FileName:        "/usr/local/bin/node",
				Args:            []string{"/usr/local/bin/node", "--require", "@something/customer-boot/bootstrap", "server.js"},
				Envs:            []string{"DD_SERVICE=bank-login-app", "NODE_OPTIONS=--require another/thing"},
				CmdlineLanguage: CmdlineLanguage{Language: "nodejs", Version: version.Must(version.NewVersion("18.0.0"))},
			},
			resultEnvs: []EnvVar{
				{Key: "NODE_OPTIONS", Value: "--require another/thing --loader " + ic.InstallerPackagePath + "/datadog-apm-library-js/experiment/node_modules/dd-trace/initialize.mjs"},
				{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
				{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
				{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
			},
		},
		{
			testName: "node with package.js",
			pi: ProcessInfo{
				FileName:        "/usr/local/bin/node",
				Args:            []string{"/usr/local/bin/node", "usm/testdata/index.js"},
				Envs:            []string{"NODE_OPTIONS=--require another/thing"},
				CmdlineLanguage: CmdlineLanguage{Language: "nodejs"},
			},
			resultEnvs: []EnvVar{
				{Key: "NODE_OPTIONS", Value: "--require another/thing --require " + ic.InstallerPackagePath + "/datadog-apm-library-js/experiment/node_modules/dd-trace/init.js"},
				{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
				{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
				{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
			},
		},
	}
	var failed bool
	for _, d := range data {
		if failed {
			break
		}
		t.Run(d.testName, func(t *testing.T) {
			result, err := cle.Process(context.Background(), d.pi, LibraryConfig{})
			if len(d.errMsg) > 0 {
				require.NotNil(t, err)
				assert.Equal(t, d.errMsg, err.Error())
			} else {
				require.NoError(t, err)
			}
			failed = !assert.ElementsMatch(t, d.resultEnvs, result.EnvsToUpdate)
		})
	}
}

func TestProcessor_Java(t *testing.T) {
	logger := zap.NewNop()
	tempDir := t.TempDir()
	resolvedTempDir, err := filepath.EvalSymlinks(tempDir)
	require.NoError(t, err)
	javaPath := filepath.Join(resolvedTempDir, "datadog-apm-library-java", "experiment", "dd-java-agent.jar")
	require.NoError(t, os.MkdirAll(javaPath, 0755))

	ic := InjectConfig{
		ImmediateTelemetry:   true,
		Platform:             PlatformDocker,
		IgnoredArguments:     IgnoredArguments{},
		InstallerPackagePath: tempDir,
		DebRpmPackagePath:    tempDir,
	}
	cle := NewCommandLineEvaluator(logger, ic, CmdlineLanguage{
		Language: "jvm",
	})
	data := []struct {
		testName   string
		pi         ProcessInfo
		resultEnvs []EnvVar
		errMsg     string
	}{
		{
			testName: "java",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR"},
			},
			resultEnvs: []EnvVar{
				{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:" + javaPath + " -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""},
				{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
				{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
				{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
			},
		},
		{
			testName: "java_javaagent_set",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-javaagent:/lib/dd/dd-java-agent.jar", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR"},
			},
			errMsg: "skipping due to ignore rules for language jvm: Service is already instrumented",
		},
		{
			testName: "java_javaagent_JAVA_TOOL_OPTIONS_set",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JAVA_TOOL_OPTIONS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			errMsg: "skipping due to ignore rules for language jvm: Service is already instrumented",
		},
		{
			testName: "java_javaagent__JAVA_OPTIONS_set",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "_JAVA_OPTIONS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			errMsg: "skipping due to ignore rules for language jvm: Service is already instrumented",
		},
		{
			testName: "java_javaagent_JDK_JAVA_OPTIONS_set",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JDK_JAVA_OPTIONS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			errMsg: "skipping due to ignore rules for language jvm: Service is already instrumented",
		},
		{
			testName: "java_javaagent_JAVA_OPTIONS_set",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JAVA_OPTIONS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			errMsg: "skipping due to ignore rules for language jvm: Service is already instrumented",
		},
		{
			testName: "java_javaagent_CATALINA_OPTS_set",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "CATALINA_OPTS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			errMsg: "skipping due to ignore rules for language jvm: Service is already instrumented",
		},
		{
			testName: "java_javaagent_JDPA_OPTS_set",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JDPA_OPTS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			errMsg: "skipping due to ignore rules for language jvm: Service is already instrumented",
		},
		{
			testName: "java_JAVA_TOOL_OPTIONS_set",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JAVA_TOOL_OPTIONS=-Xmx1024m"},
			},
			resultEnvs: []EnvVar{
				{Key: "JAVA_TOOL_OPTIONS", Value: "-Xmx1024m -javaagent:" + javaPath + " -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""},
				{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
				{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
				{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
			},
		},
		{
			testName: "java_ust_set",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "DD_ENV=dev", "DD_SERVICE=my-service", "DD_VERSION=1.0"},
			},
			resultEnvs: []EnvVar{
				{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
				{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:" + javaPath + " -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""},
				{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
				{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
			},
		},
		{
			testName: "java_version",
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-version"},
				Envs:     []string{"FOO=BAR", "DD_ENV=dev", "DD_SERVICE=my-service", "DD_VERSION=1.0"},
			},
			errMsg: "skipping due to ignore rules for language jvm: Argument on builtin ignore list",
		},
	}
	var failed bool
	for _, d := range data {
		if failed {
			break
		}
		if d.testName == "dotnet" && runtime.GOOS != "linux" {
			t.Skip("skipping .NET test on non-linux platform; TODO we should test the error")
			continue
		}
		t.Run(d.testName, func(t *testing.T) {
			result, err := cle.Process(context.Background(), d.pi, LibraryConfig{})
			if len(d.errMsg) > 0 {
				require.NotNil(t, err)
				assert.Equal(t, d.errMsg, err.Error())
			} else {
				require.NoError(t, err)
			}
			failed = !assert.ElementsMatch(t, d.resultEnvs, result.EnvsToUpdate)
		})
	}
}

func TestProcessor(t *testing.T) {
	logger := zap.NewNop()
	tempDir := t.TempDir()
	resolvedTempDir, err := filepath.EvalSymlinks(tempDir)
	require.NoError(t, err)
	javaPath := filepath.Join(resolvedTempDir, "datadog-apm-library-java", "experiment", "dd-java-agent.jar")
	dotnetPath := filepath.Join(resolvedTempDir, "datadog-apm-library-dotnet", "experiment", "Datadog.Trace.ClrProfiler.Native.so")
	dotnetHome := filepath.Join(resolvedTempDir, "datadog-apm-library-dotnet", "experiment")
	require.NoError(t, os.MkdirAll(javaPath, 0755))
	require.NoError(t, os.MkdirAll(dotnetPath, 0755))
	ic := InjectConfig{
		ImmediateTelemetry:   true,
		Platform:             PlatformDocker,
		IgnoredArguments:     IgnoredArguments{},
		InstallerPackagePath: resolvedTempDir,
	}
	cle := NewCommandLineEvaluator(logger, ic, CmdlineLanguage{})
	data := []struct {
		testName   string
		pi         ProcessInfo
		resultEnvs []EnvVar
		errMsg     string
	}{
		{
			testName: "dotnet",
			pi: ProcessInfo{
				FileName: "dotnet",
				Args:     []string{"dotnet", "myproc.dll"},
				Envs: []string{
					"FOO=BAR",
				},
			},
			resultEnvs: []EnvVar{
				{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
				{Key: "DD_DOTNET_TRACER_HOME", Value: dotnetHome},
				{Key: "CORECLR_ENABLE_PROFILING", Value: "1"},
				{Key: "CORECLR_PROFILER", Value: "{846F5F1C-F9AE-4B07-969E-05C26BC060D8}"},
				{Key: "CORECLR_PROFILER_PATH", Value: dotnetPath},
				{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
				{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
			},
		},
		{
			testName: "dotnet_already_instrumented",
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
			},
			errMsg: "skipping due to ignore rules for language dotnet: Service is already instrumented",
		},
	}
	var failed bool
	for _, d := range data {
		if failed {
			break
		}
		if strings.HasPrefix(d.testName, "dotnet") && runtime.GOOS != "linux" {
			t.Skip("skipping .NET test on non-linux platform; TODO we should test the error")
			continue
		}
		t.Run(d.testName, func(t *testing.T) {
			result, err := cle.Process(context.Background(), d.pi, LibraryConfig{})
			if len(d.errMsg) > 0 {
				require.NotNil(t, err)
				assert.Equal(t, d.errMsg, err.Error())
			} else {
				assert.Nil(t, err)
			}
			failed = !assert.ElementsMatch(t, d.resultEnvs, result.EnvsToUpdate)
		})
	}
}
