//go:build linux

package preload_go

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"go.uber.org/zap"

	"github.com/hashicorp/go-version"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/inject"
	"github.com/datadog/preload_go/metadata"
	"github.com/datadog/preload_go/processor"
	"github.com/datadog/preload_go/telemetry"
	"github.com/datadog/preload_go/telemetry/message"
	"github.com/datadog/preload_go/telemetry/series"
)

type TestTelemetryClient struct {
	Ti     telemetry.Meta
	Series []telemetry.Series
}

func (ttc *TestTelemetryClient) Incr(ti telemetry.Meta, series ...telemetry.Series) {
	ttc.Ti = ti
	ttc.Series = append(ttc.Series, series...)
}

func (ttc *TestTelemetryClient) Log(ti telemetry.Meta, log *message.Log) {}

func (ttc *TestTelemetryClient) Flush(ctx context.Context) error { return nil }

func (tcc *TestTelemetryClient) AddDefaultMetricTags(_ []string) {}

func (tcc *TestTelemetryClient) AddInjectionMetadata(ti telemetry.Meta, im *metadata.InjectionMetadata) {
}

type TestLangProcessor struct {
	IgnoreType           processor.IgnoreType
	MatchFlag            bool
	Location             string
	LanguageSupportError bool
}

var ErrTLP = errors.New("error")

func (t TestLangProcessor) LanguageSupport(pi ProcessInfo) ([]env.Var, error) {
	if t.LanguageSupportError {
		return nil, ErrTLP
	}
	return []env.Var{
		{Key: "enable", Value: "true"},
	}, nil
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

func (t TestLangProcessor) Ignore(args []string, envs []string) processor.IgnoreType {
	return t.IgnoreType
}

func TestCommandLineEvaluatorProcess(t *testing.T) {
	data := []struct {
		name       string
		processors []processor.Processor
		pi         ProcessInfo
		err        error
		pir        ProcessInfoResult
		ttc        TestTelemetryClient
	}{
		{
			name: "success",
			processors: []processor.Processor{
				TestLangProcessor{
					IgnoreType: processor.IgnoreTypeNone,
					MatchFlag:  true,
					Location:   t.TempDir(),
				},
			},
			err: nil,
			pir: ProcessInfoResult{
				Found: true,
				EnvsToUpdate: []env.Var{
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
					{Key: "DD_TAGS", Value: "_dd.injection.mode:"},
					{Key: "enable", Value: "true"},
					{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
				},
			},
			ttc: TestTelemetryClient{
				Ti: telemetry.Meta{
					Language: "test",
				},
				Series: []telemetry.Series{
					series.New("inject.success", series.WithCount()),
				},
			},
		},
		{
			name: "missing_language",
			processors: []processor.Processor{
				TestLangProcessor{
					IgnoreType: processor.IgnoreTypeNone,
					MatchFlag:  true,
					Location:   "not_installed",
				},
			},
			err: processor.MissingLanguageError{Language: "test"},
			pir: ProcessInfoResult{
				Found:        false,
				EnvsToUpdate: nil,
			},
			ttc: TestTelemetryClient{
				Ti: telemetry.Meta{
					Language: "test",
				},
				Series: []telemetry.Series{
					series.New("inject.skip", series.WithCount(), series.WithTags(
						"reason:library_not_installed",
					)),
				},
			},
		},
		{
			name: "lang_support_error",
			processors: []processor.Processor{
				TestLangProcessor{
					IgnoreType:           processor.IgnoreTypeNone,
					MatchFlag:            true,
					Location:             t.TempDir(),
					LanguageSupportError: true,
				},
			},
			err: processor.LanguageSupportError{Reason: ErrTLP},
			pir: ProcessInfoResult{
				Found:        false,
				EnvsToUpdate: nil,
			},
			ttc: TestTelemetryClient{
				Ti: telemetry.Meta{
					Language: "test",
				},
				Series: []telemetry.Series{
					series.New("inject.error", series.WithCount(), series.WithTags(
						"reason:error_language_support_error",
					)),
				},
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			tc := TestTelemetryClient{}
			cle := CommandLineEvaluator{
				LangInterpretor: d.processors[0],
				IC: inject.Config{
					ImmediateTelemetry: true,
					Logger:             zap.NewNop(),
				},
				tc: &tc,
				im: &metadata.InjectionMetadata{},
			}
			pir, err := cle.Process(context.Background(), d.pi)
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

func TestCommandLineEvaluatorProcessTelemetryLanguageVersion(t *testing.T) {
	tc := TestTelemetryClient{}
	langVersion := version.Must(version.NewVersion("1.25.7"))

	cle := CommandLineEvaluator{
		LangInterpretor: TestLangProcessor{
			IgnoreType: processor.IgnoreTypeNone,
			MatchFlag:  true,
			Location:   t.TempDir(),
		},
		IC: inject.Config{
			ImmediateTelemetry: true,
			Logger:             zap.NewNop(),
		},
		tc: &tc,
		im: &metadata.InjectionMetadata{},
	}

	_, err := cle.Process(context.Background(), ProcessInfo{
		FileName: "/usr/local/bin/memfd_check_go",
		Args:     []string{"/usr/local/bin/memfd_check_go"},
		CmdlineLanguage: inject.CmdlineLanguage{
			Language: "go",
			Version:  langVersion,
		},
	})
	require.NoError(t, err)
	assert.Equal(t, "1.25.7", tc.Ti.LanguageVersion)
}

func TestProcessor_Node(t *testing.T) {
	logger := zap.NewNop()
	tempDir := t.TempDir()
	resolvedTempDir, err := filepath.EvalSymlinks(tempDir)
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(resolvedTempDir, "datadog-apm-library-js", "experiment", "node_modules", "dd-trace", "init.js"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(resolvedTempDir, "datadog-apm-library-js", "experiment", "node_modules", "dd-trace", "initialize.mjs"), 0o755))

	ic := inject.Config{
		ImmediateTelemetry:   true,
		Platform:             telemetry.PlatformDocker,
		InstallerPackagePath: resolvedTempDir,
		Logger:               logger,
	}
	cle, matched := NewCommandLineEvaluator(ic, inject.CmdlineLanguage{Language: "nodejs"})
	require.True(t, matched)
	data := []struct {
		testName   string
		pi         ProcessInfo
		resultEnvs []env.Var
		errMsg     string
	}{
		{
			testName: "node",
			pi: ProcessInfo{
				FileName:        "/usr/local/bin/node",
				Args:            []string{"/usr/local/bin/node", "--require", "@something/customer-boot/bootstrap", "server.js"},
				Envs:            []string{"DD_SERVICE=bank-login-app"},
				CmdlineLanguage: inject.CmdlineLanguage{Language: "nodejs"},
			},
			resultEnvs: []env.Var{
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
				CmdlineLanguage: inject.CmdlineLanguage{Language: "nodejs", Version: version.Must(version.NewVersion("18.0.0"))},
			},
			resultEnvs: []env.Var{
				{Key: "NODE_OPTIONS", Value: "--require another/thing --require " + ic.InstallerPackagePath + "/datadog-apm-library-js/experiment/node_modules/dd-trace/init.js"},
				{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
				{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
				{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
			},
		},
		{
			testName: "node_node_options with ESM",
			pi: ProcessInfo{
				FileName:        "/usr/local/bin/node",
				Args:            []string{"/usr/local/bin/node", "--require", "@something/customer-boot/bootstrap", "server.js"},
				Envs:            []string{"DD_SERVICE=bank-login-app", "NODE_OPTIONS=--require another/thing", "DD_NODEJS_EXPERIMENTAL_ESM=true"},
				CmdlineLanguage: inject.CmdlineLanguage{Language: "nodejs", Version: version.Must(version.NewVersion("18.0.0"))},
			},
			resultEnvs: []env.Var{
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
				CmdlineLanguage: inject.CmdlineLanguage{Language: "nodejs"},
			},
			resultEnvs: []env.Var{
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
			result, err := cle.Process(context.Background(), d.pi)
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

func TestProcessor_Go(t *testing.T) {
	logger := zap.NewNop()
	langVersion := version.Must(version.NewVersion("1.25.7"))

	ic := inject.Config{
		ImmediateTelemetry: true,
		Platform:           telemetry.PlatformNone,
		Logger:             logger,
	}

	cle, matched := NewCommandLineEvaluator(ic, inject.CmdlineLanguage{
		Language: "go",
		Version:  langVersion,
	})
	require.True(t, matched)

	result, err := cle.Process(context.Background(), ProcessInfo{
		FileName: "/usr/local/bin/memfd_check_go",
		Args:     []string{"/usr/local/bin/memfd_check_go"},
		Envs:     []string{"DD_TAGS=env:dev"},
		CmdlineLanguage: inject.CmdlineLanguage{
			Language: "go",
			Version:  langVersion,
		},
	})
	require.NoError(t, err)

	assert.ElementsMatch(t, []env.Var{
		{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
		{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
		{Key: "DD_TAGS", Value: "_dd.injection.mode:host,env:dev"},
	}, result.EnvsToUpdate)
}

func TestProcessor_Java(t *testing.T) {
	logger := zap.NewNop()
	tempDir := t.TempDir()
	resolvedTempDir, err := filepath.EvalSymlinks(tempDir)
	require.NoError(t, err)
	javaPath := filepath.Join(resolvedTempDir, "datadog-apm-library-java", "experiment", "dd-java-agent.jar")
	require.NoError(t, os.MkdirAll(javaPath, 0o755))

	ic := inject.Config{
		ImmediateTelemetry:   true,
		Platform:             telemetry.PlatformDocker,
		InstallerPackagePath: tempDir,
		DebRpmPackagePath:    tempDir,
		Logger:               logger,
	}
	cle, matched := NewCommandLineEvaluator(ic, inject.CmdlineLanguage{Language: "jvm"})
	require.True(t, matched)
	data := []struct {
		testName   string
		pi         ProcessInfo
		resultEnvs []env.Var
		errMsg     string
	}{
		{
			testName: "java_version_24",
			pi: ProcessInfo{
				FileName:        "java",
				Args:            []string{"java", "-jar", "Foo.jar"},
				Envs:            []string{"FOO=BAR"},
				CmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion("24.0.0"))},
			},
			resultEnvs: []env.Var{
				{Key: "JAVA_TOOL_OPTIONS", Value: "--enable-native-access=ALL-UNNAMED -javaagent:" + javaPath + " -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""},
				{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
				{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
				{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
			},
		},
		{
			testName: "java_version_23",
			pi: ProcessInfo{
				FileName:        "java",
				Args:            []string{"java", "-jar", "Foo.jar"},
				Envs:            []string{"FOO=BAR"},
				CmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion("23.0.0"))},
			},
			resultEnvs: []env.Var{
				{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:" + javaPath + " -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""},
				{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
				{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
				{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
			},
		},
		{
			testName: "java_version_unknown",
			pi: ProcessInfo{
				FileName:        "java",
				Args:            []string{"java", "-jar", "Foo.jar"},
				Envs:            []string{"FOO=BAR"},
				CmdlineLanguage: inject.CmdlineLanguage{Language: "jvm"},
			},
			resultEnvs: []env.Var{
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
			testName: "java_JAVA_TOOL_OPTIONS_set_version_24",
			pi: ProcessInfo{
				FileName:        "java",
				Args:            []string{"java", "-jar", "Foo.jar"},
				Envs:            []string{"FOO=BAR", "JAVA_TOOL_OPTIONS=-Xmx1024m"},
				CmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion("24.0.0"))},
			},
			resultEnvs: []env.Var{
				{Key: "JAVA_TOOL_OPTIONS", Value: "-Xmx1024m --enable-native-access=ALL-UNNAMED -javaagent:" + javaPath + " -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""},
				{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
				{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
				{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
			},
		},
		{
			testName: "java_JAVA_TOOL_OPTIONS_set_version_23",
			pi: ProcessInfo{
				FileName:        "java",
				Args:            []string{"java", "-jar", "Foo.jar"},
				Envs:            []string{"FOO=BAR", "JAVA_TOOL_OPTIONS=-Xmx1024m"},
				CmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion("23.0.0"))},
			},
			resultEnvs: []env.Var{
				{Key: "JAVA_TOOL_OPTIONS", Value: "-Xmx1024m -javaagent:" + javaPath + " -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""},
				{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
				{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
				{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
			},
		},
		{
			testName: "java_ust_set_version_24",
			pi: ProcessInfo{
				FileName:        "java",
				Args:            []string{"java", "-jar", "Foo.jar"},
				Envs:            []string{"FOO=BAR", "DD_ENV=dev", "DD_SERVICE=my-service", "DD_VERSION=1.0"},
				CmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion("24.0.0"))},
			},
			resultEnvs: []env.Var{
				{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
				{Key: "JAVA_TOOL_OPTIONS", Value: "--enable-native-access=ALL-UNNAMED -javaagent:" + javaPath + " -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""},
				{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
				{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]},
			},
		},
		{
			testName: "java_ust_set_version_23",
			pi: ProcessInfo{
				FileName:        "java",
				Args:            []string{"java", "-jar", "Foo.jar"},
				Envs:            []string{"FOO=BAR", "DD_ENV=dev", "DD_SERVICE=my-service", "DD_VERSION=1.0"},
				CmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion("23.0.0"))},
			},
			resultEnvs: []env.Var{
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
		t.Run(d.testName, func(t *testing.T) {
			result, err := cle.Process(context.Background(), d.pi)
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
	require.NoError(t, os.MkdirAll(javaPath, 0o755))
	require.NoError(t, os.MkdirAll(dotnetPath, 0o755))
	ic := inject.Config{
		ImmediateTelemetry:   true,
		Platform:             telemetry.PlatformDocker,
		InstallerPackagePath: resolvedTempDir,
		Logger:               logger,
	}
	cle, matched := NewCommandLineEvaluator(ic, inject.CmdlineLanguage{Language: "dotnet"})
	require.True(t, matched)
	data := []struct {
		testName   string
		pi         ProcessInfo
		resultEnvs []env.Var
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
			resultEnvs: []env.Var{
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
		if runtime.GOOS != "linux" {
			t.Skip("skipping .NET test on non-linux platform; TODO we should test the error")
			continue
		}
		t.Run(d.testName, func(t *testing.T) {
			result, err := cle.Process(context.Background(), d.pi)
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
