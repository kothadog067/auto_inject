//go:build linux

package processor

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/go-version"
	"go.uber.org/zap"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/inject"
)

func Test_LangPanics(t *testing.T) {
	logger := zap.NewNop()
	ic := inject.Config{Logger: logger}
	for _, p := range []Processor{
		&DotNet{ic, nil},
		&Python{ic, nil},
		&Java{ic, nil},
		&Ruby{ic, nil},
		&Node{ic, nil},
		&PHP{ic, nil},
	} {
		t.Run(p.Name(), func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Ignore() should not panic")
				}
			}()

			_ = p.Ignore(nil, nil)
		})
	}
}

func TestIgnoreJava(t *testing.T) {
	bpj := Java{
		Config: inject.Config{
			Logger: zap.NewNop(),
		},
	}
	data := []struct {
		name   string
		cmd    string
		args   []string
		result IgnoreType
	}{
		{
			name:   "match_ignore_builtIn",
			cmd:    "/usr/local/bin/java",
			args:   []string{"java", "-version"},
			result: IgnoreTypeBuiltinArg,
		},
		{
			name:   "match_nothing",
			cmd:    "/usr/local/bin/java",
			args:   []string{"java", "-jar", "Foo.jar"},
			result: IgnoreTypeNone,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := bpj.Ignore(d.args, []string{""})
			if diff := cmp.Diff(result, d.result); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestIgnoreDotnet(t *testing.T) {
	bpj := DotNet{
		Config: inject.Config{
			Logger: zap.NewNop(),
		},
	}
	data := []struct {
		name      string
		cmd       string
		args      []string
		directory string
		result    IgnoreType
	}{
		{
			name:   "match_builtin_ignore",
			cmd:    "dotnet",
			args:   []string{"dotnet", "build", "-c", "Release"},
			result: IgnoreTypeNotService,
		},
		{
			name:   "match_nothing",
			cmd:    "dotnet",
			args:   []string{"dotnet", "MinimalWebApp.dll"},
			result: IgnoreTypeNone,
		},
		{
			name:   "match_nothing_with_build_as_run_parameter",
			cmd:    "dotnet",
			args:   []string{"dotnet", "run", "--", "-p", "build"},
			result: IgnoreTypeNone,
		},
		{
			name:      "no_ignore_binary_dll",
			cmd:       "is_dot_net",
			args:      []string{"testdata/dotnettest/binary_dll/is_dot_net"},
			directory: "binary_dll",
			result:    IgnoreTypeNone,
		},
		{
			name:   "ignore_binary_dll_instrumented",
			cmd:    "is_dot_net",
			args:   []string{"testdata/dotnettest/binary_dll_instrumented/is_dot_net"},
			result: IgnoreTypeAlreadyInstrumented,
		},
		{
			name:   "no_ignore_binary_dll_instrumented_dd",
			cmd:    "is_dot_net",
			args:   []string{"testdata/dotnettest/binary_dll_instrumented_dd/is_dot_net"},
			result: IgnoreTypeNone,
		},
		{
			name:   "no_ignore_binary_only",
			cmd:    "is_dot_net",
			args:   []string{"testdata/dotnettest/binary_only/is_dot_net"},
			result: IgnoreTypeNone,
		},
		{
			name:   "ignore_binary_only_instrumented",
			cmd:    "is_dot_net_instrumented",
			args:   []string{"testdata/dotnettest/binary_only_instrumented/is_dot_net_instrumented"},
			result: IgnoreTypeAlreadyInstrumented,
		},
		{
			name:   "no_ignore_dotnet_launcher",
			cmd:    "dotnet",
			args:   []string{"dotnet", "testdata/dotnettest/dotnet_launcher/is_dot_net.dll"},
			result: IgnoreTypeNone,
		},
		{
			name:   "ignore_dotnet_launcher_instrumented",
			cmd:    "dotnet",
			args:   []string{"dotnet", "testdata/dotnettest/dotnet_launcher_instrumented/is_dot_net.dll"},
			result: IgnoreTypeAlreadyInstrumented,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := bpj.Ignore(d.args, []string{""})
			assert.Equal(t, d.result, result)
		})
	}
}

func TestIgnorePython(t *testing.T) {
	bpj := Python{
		Config: inject.Config{
			Logger: zap.NewNop(),
		},
	}
	data := []struct {
		name   string
		cmd    string
		args   []string
		result IgnoreType
	}{
		{
			name:   "match_nothing",
			cmd:    "python",
			args:   []string{"python", "-c", "print('Real Python')"},
			result: IgnoreTypeNone,
		},
		{
			name:   "match_nothing_2",
			cmd:    "python",
			args:   []string{"python", "myscript.py", "arg1", "arg2", "arg3"},
			result: IgnoreTypeNone,
		},
		{
			name:   "ignore_ansible",
			cmd:    "/usr/bin/python3",
			args:   []string{"/usr/bin/python3", "/home/vagrant/.ansible/tmp/ansible-tmp-1709647408.640815-1623174-195895758808250/AnsiballZ_command.py"},
			result: IgnoreTypeNotService,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := bpj.Ignore(d.args, []string{""})
			if diff := cmp.Diff(result, d.result); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestIgnoreNodejs(t *testing.T) {
	bpj := Node{
		Config: inject.Config{
			Logger: zap.NewNop(),
		},
	}
	data := []struct {
		name   string
		cmd    string
		args   []string
		result IgnoreType
	}{
		{
			name:   "match_nothing",
			cmd:    "node",
			args:   []string{"node", "example.js", "-a", "-b", "-c"},
			result: IgnoreTypeNone,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := bpj.Ignore(d.args, []string{""})
			if diff := cmp.Diff(result, d.result); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestIgnoreRuby(t *testing.T) {
	bpj := Ruby{
		Config: inject.Config{
			Logger: zap.NewNop(),
		},
	}
	data := []struct {
		name   string
		cmd    string
		args   []string
		result IgnoreType
	}{
		{
			name:   "match_nothing",
			cmd:    "ruby",
			args:   []string{"ruby", "-w", "-", "Hello World"},
			result: IgnoreTypeNone,
		},
		{
			name:   "match_nothing_1",
			cmd:    "ruby",
			args:   []string{"ruby", "my_cat.rb", "test1", "test2"},
			result: IgnoreTypeNone,
		},
		{
			name:   "match_bundle_nothing",
			cmd:    "bundle",
			args:   []string{"bundle", "config", "build.pg", "--with-pg-config=/path/to/pg_config"},
			result: IgnoreTypeNone,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := bpj.Ignore(d.args, []string{""})
			if diff := cmp.Diff(result, d.result); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestIgnorePHP(t *testing.T) {
	bpj := PHP{
		Config: inject.Config{
			Logger: zap.NewNop(),
		},
	}

	data := []struct {
		name   string
		cmd    string
		args   []string
		result IgnoreType
	}{
		{
			name:   "match_nothing",
			cmd:    "php",
			args:   []string{"php", "-r", "echo 'hello';"},
			result: IgnoreTypeNone,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := bpj.Ignore(d.args, []string{""})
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
		result IgnoreType
	}{
		{
			name:   "empty_env",
			env:    nil,
			result: IgnoreTypeNone,
		},
		{
			name:   "env_no_pwd",
			env:    []string{"FOO=BAR", "ABC=123"},
			result: IgnoreTypeNone,
		},
		{
			name:   "env_has_pwd_no_pj",
			env:    []string{"FOO=BAR", "ABC=123", "PWD=" + dir + "/testdata/pkgjson/no_pj"},
			result: IgnoreTypeNone,
		},
		{
			name:   "env_has_pwd_has_pj_no_trace",
			env:    []string{"FOO=BAR", "ABC=123", "PWD=" + dir + "/testdata/pkgjson/has_pj/no_trace"},
			result: IgnoreTypeNone,
		},
		{
			name:   "env_has_pwd_has_pj_has_trace",
			env:    []string{"FOO=BAR", "ABC=123", "PWD=" + dir + "/testdata/pkgjson/has_pj/has_trace"},
			result: IgnoreTypeAlreadyInstrumented,
		},
		{
			name:   "env_has_pwd_has_pj_has_parent_trace",
			env:    []string{"FOO=BAR", "ABC=123", "PWD=" + dir + "/testdata/pkgjson/has_pj/pj_parent"},
			result: IgnoreTypeAlreadyInstrumented,
		},
	}
	n := Node{
		Config: inject.Config{
			Logger: zap.NewNop(),
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := n.Ignore(nil, d.env)
			if d.result != result {
				t.Errorf("expected %v, got %v", d.result, result)
			}
		})
	}
}

func Test_mergedEnvVars(t *testing.T) {
	data := []struct {
		name    string
		envs    []string
		toMerge []env.ValMerge
		result  []env.Var
		err     error
	}{
		{
			name:    "empty",
			envs:    []string{},
			toMerge: []env.ValMerge{},
		},
		{
			name: "single append into empty key",
			envs: []string{"FOO=", "OTHER=VAL"},
			toMerge: []env.ValMerge{
				{
					Name: "FOO",
					Val:  "BAZ",
					Sep:  " ",
				},
			},
			result: []env.Var{{Key: "FOO", Value: " BAZ"}},
		},
		{
			name: "single prepend into empty key",
			envs: []string{"FOO=", "OTHER=VAL"},
			toMerge: []env.ValMerge{
				{
					Name:    "FOO",
					Val:     "BAZ",
					Sep:     " ",
					Prepend: true,
				},
			},
			result: []env.Var{{Key: "FOO", Value: "BAZ "}},
		},
		{
			name: "single merge",
			envs: []string{"FOO=BAR", "OTHER=VAL"},
			toMerge: []env.ValMerge{
				{
					Name: "FOO",
					Val:  "BAZ",
					Sep:  ":",
				},
			},
			result: []env.Var{{Key: "FOO", Value: "BAR:BAZ"}},
		},
		{
			name: "double merge",
			envs: []string{"FOO=BAR", "OTHER=VAL"},
			toMerge: []env.ValMerge{
				{
					Name: "FOO",
					Val:  "BAZ",
					Sep:  ":",
				},
				{
					Name: "OTHER",
					Val:  "VAL2",
					Sep:  ",",
				},
			},
			result: []env.Var{{Key: "FOO", Value: "BAR:BAZ"}, {Key: "OTHER", Value: "VAL,VAL2"}},
		},
		{
			name: "val too long",
			envs: []string{"FOO=BAR"},
			toMerge: []env.ValMerge{
				{
					Name:   "FOO",
					Val:    strings.Repeat("A", 1000),
					MaxLen: 1000,
				},
			},
			err: fmt.Errorf("env var FOO is too long to merge"),
		},
		{
			name: "single merge prepend",
			envs: []string{"FOO=BAR", "OTHER=VAL"},
			toMerge: []env.ValMerge{
				{
					Name:    "FOO",
					Val:     "BAZ",
					Sep:     ":",
					Prepend: true,
				},
			},
			result: []env.Var{{Key: "FOO", Value: "BAZ:BAR"}},
		},
		{
			name: "double merge prepend",
			envs: []string{"FOO=BAR", "OTHER=VAL"},
			toMerge: []env.ValMerge{
				{
					Name:    "FOO",
					Val:     "BAZ",
					Sep:     ":",
					Prepend: true,
				},
				{
					Name:    "OTHER",
					Val:     "VAL2",
					Sep:     ",",
					Prepend: true,
				},
			},
			result: []env.Var{{Key: "FOO", Value: "BAZ:BAR"}, {Key: "OTHER", Value: "VAL2,VAL"}},
		},
		{
			name: "double merge mixed prepend",
			envs: []string{"FOO=BAR", "OTHER=VAL"},
			toMerge: []env.ValMerge{
				{
					Name:    "FOO",
					Val:     "BAZ",
					Sep:     ":",
					Prepend: true,
				},
				{
					Name:    "OTHER",
					Val:     "VAL2",
					Sep:     ",",
					Prepend: false,
				},
			},
			result: []env.Var{{Key: "FOO", Value: "BAZ:BAR"}, {Key: "OTHER", Value: "VAL,VAL2"}},
		},
		{
			name: "val too long prepend",
			envs: []string{"FOO=BAR"},
			toMerge: []env.ValMerge{
				{
					Name:    "FOO",
					Val:     strings.Repeat("A", 1000),
					MaxLen:  1000,
					Prepend: true,
				},
			},
			err: fmt.Errorf("env var FOO is too long to merge"),
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result, err := env.Merged(d.envs, d.toMerge)
			if d.err != nil {
				assert.Error(t, err)
				assert.Equal(t, d.err.Error(), err.Error())
				return
			}
			assert.NoError(t, err)
			assert.ElementsMatch(t, d.result, result)
		})
	}
}

func Test_JavaLanguageSupport(t *testing.T) {
	ic := inject.Config{DebRpmPackagePath: os.TempDir(), Logger: zap.NewNop()}

	// The java processor detects the presence of the jar file
	// before setting the tool options. We create a fake jar to
	// trick the processor into injecting for the test.
	javadir := path.Join(ic.DebRpmPackagePath, "java")
	err := os.MkdirAll(javadir, 0770)
	require.NoError(t, err)
	defer os.RemoveAll(javadir)
	f, err := os.Create(path.Join(javadir, "dd-java-agent.jar"))
	require.NoError(t, err)
	err = f.Close()
	require.NoError(t, err)

	j := Java{Config: ic}
	agentOptWithFlag := fmt.Sprintf(
		"--enable-native-access=ALL-UNNAMED -javaagent:%s/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %%p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %%p\"",
		j.InstallationLocation(),
	)
	agentOptWithoutFlag := fmt.Sprintf(
		"-javaagent:%s/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %%p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %%p\"",
		j.InstallationLocation(),
	)
	data := []struct {
		name            string
		env             []string
		cmdlineLanguage inject.CmdlineLanguage
		out             []env.Var
		err             error
	}{
		{
			name:            "empty env version 24",
			env:             []string{},
			cmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion("24.0.0"))},
			out: []env.Var{
				{Key: "JAVA_TOOL_OPTIONS", Value: agentOptWithFlag},
			},
		},
		{
			name:            "empty env version 23",
			env:             []string{},
			cmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion("23.0.0"))},
			out: []env.Var{
				{Key: "JAVA_TOOL_OPTIONS", Value: agentOptWithoutFlag},
			},
		},
		{
			name:            "empty env version unknown",
			env:             []string{},
			cmdlineLanguage: inject.CmdlineLanguage{Language: "jvm"},
			out: []env.Var{
				{Key: "JAVA_TOOL_OPTIONS", Value: agentOptWithoutFlag},
			},
		},
		{
			name:            "existing java tool options version 24",
			env:             []string{"JAVA_TOOL_OPTIONS=-agentlib:hprof"},
			cmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion("24.0.0"))},
			out: []env.Var{
				{Key: "JAVA_TOOL_OPTIONS", Value: "-agentlib:hprof " + agentOptWithFlag},
			},
		},
		{
			name:            "existing java tool options version 23",
			env:             []string{"JAVA_TOOL_OPTIONS=-agentlib:hprof"},
			cmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion("23.0.0"))},
			out: []env.Var{
				{Key: "JAVA_TOOL_OPTIONS", Value: "-agentlib:hprof " + agentOptWithoutFlag},
			},
		},
		{
			name:            "existing java tool options too long",
			env:             []string{"JAVA_TOOL_OPTIONS=" + strings.Repeat("a", 1024)},
			cmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion("24.0.0"))},
			out:             nil,
			err:             fmt.Errorf("skip injection: env var JAVA_TOOL_OPTIONS is too long to merge"),
		},
		{
			name:            "max supported version allowed",
			env:             []string{},
			cmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion(fmt.Sprintf("%d.0.0", javaMaxVersionSupported)))},
			out: []env.Var{
				{Key: "JAVA_TOOL_OPTIONS", Value: agentOptWithFlag},
			},
		},
		{
			name:            "version above max blocked",
			env:             []string{},
			cmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion(fmt.Sprintf("%d.0.0", javaMaxVersionSupported+1)))},
			out:             nil,
			err:             fmt.Errorf("skip injection: Java version %d.0.0 is greater than maximum supported version %d and is not supported. Set DD_INJECT_FORCE=1 to allow instrumentation of unsupported versions.", javaMaxVersionSupported+1, javaMaxVersionSupported),
		},
		{
			name:            "version above max allowed with DD_INJECT_FORCE",
			env:             []string{"DD_INJECT_FORCE=1"},
			cmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion(fmt.Sprintf("%d.0.0", javaMaxVersionSupported+1)))},
			out: []env.Var{
				{Key: "JAVA_TOOL_OPTIONS", Value: agentOptWithFlag},
			},
		},
		{
			name:            "version above max allowed with DD_INJECT_FORCE=true",
			env:             []string{"DD_INJECT_FORCE=true"},
			cmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion(fmt.Sprintf("%d.0.0", javaMaxVersionSupported+1)))},
			out: []env.Var{
				{Key: "JAVA_TOOL_OPTIONS", Value: agentOptWithFlag},
			},
		},
		{
			name:            "DD_JAVA_MAX_VERSION_SUPPORTED=23 blocks Java 25",
			env:             []string{"DD_JAVA_MAX_VERSION_SUPPORTED=23"},
			cmdlineLanguage: inject.CmdlineLanguage{Language: "jvm", Version: version.Must(version.NewVersion("25.0.0"))},
			out:             nil,
			err:             fmt.Errorf("skip injection: Java version 25.0.0 is greater than maximum supported version 23 and is not supported. Set DD_INJECT_FORCE=1 to allow instrumentation of unsupported versions."),
		},
		{
			name: "existing OnError option ins JAVA_TOOL_OPTIONS",
			env: []string{
				"JAVA_TOOL_OPTIONS=-XX:OnError=/custom/handler.sh",
			},
			out: []env.Var{
				{Key: "JAVA_TOOL_OPTIONS", Value: "-XX:OnError=/custom/handler.sh -javaagent:" + j.InstallationLocation() + "/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""},
			},
		},
		{
			name: "existing OnOutOfMemoryError option in JAVA_TOOL_OPTIONS",
			env: []string{
				"JAVA_TOOL_OPTIONS=-XX:OnOutOfMemoryError=/custom/oom.sh",
			},
			out: []env.Var{
				{Key: "JAVA_TOOL_OPTIONS", Value: "-XX:OnOutOfMemoryError=/custom/oom.sh -javaagent:" + j.InstallationLocation() + "/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log"},
			},
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result, err := j.LanguageSupport(inject.Process{Envs: d.env, CmdlineLanguage: d.cmdlineLanguage})
			if d.err != nil {
				assert.Error(t, err)
				assert.Equal(t, d.err.Error(), err.Error())
				return
			}
			assert.ElementsMatch(t, d.out, result)
		})
	}
}

func Test_JavaMissingJAR(t *testing.T) {
	ic := inject.Config{DebRpmPackagePath: os.TempDir(), Logger: zap.NewNop()}
	j := Java{Config: ic}
	_, err := j.LanguageSupport(inject.Process{})
	assert.Error(t, err)

	pattern := `skip injection: stat .+: no such file or directory`
	re := regexp.MustCompile(pattern)
	assert.True(t, re.MatchString(err.Error()), "expected error to match pattern %q, got %q", pattern, err.Error())
}

func Test_PythonLanguageSupport(t *testing.T) {
	ic := inject.Config{InstallerPackagePath: os.TempDir(), Logger: zap.NewNop()}
	p := Python{Config: ic}
	pyPath := p.InstallationLocation()
	data := []struct {
		name    string
		env     []string
		out     []env.Var
		err     error
		version *version.Version
	}{
		{
			name:    "empty env",
			env:     []string{},
			out:     []env.Var{{Key: "PYTHONPATH", Value: pyPath}},
			version: version.Must(version.NewVersion("3.7.0")),
		},
		{
			name:    "existing python path",
			env:     []string{"PYTHONPATH=/some/path"},
			out:     []env.Var{{Key: "PYTHONPATH", Value: "/some/path:" + pyPath}},
			version: version.Must(version.NewVersion("3.7.0")),
		},
		{
			name:    "existing python path 2",
			env:     []string{"PYTHONPATH=/python/path:" + pyPath + ":/bim/baz"},
			out:     []env.Var{{Key: "PYTHONPATH", Value: "/python/path:/bim/baz:" + pyPath}},
			version: version.Must(version.NewVersion("3.7.0")),
		},
		{
			name:    "existing python path 3",
			env:     []string{"PYTHONPATH=" + pyPath + "/python/path:/bim/baz"},
			out:     []env.Var{{Key: "PYTHONPATH", Value: pyPath + "/python/path:/bim/baz:" + pyPath}},
			version: version.Must(version.NewVersion("3.7.0")),
		},
		{
			name:    "existing python path",
			env:     []string{"PYTHONPATH=/some/path"},
			out:     nil,
			version: version.Must(version.NewVersion("3.0.0")),
			err: SkipLanguageSupportError{
				ReasonTag: "python_3.0.0",
				Reason:    "python version 3.0.0 not supported, must be >= 3.7.0",
			},
		},
		{
			name: "existing python path",
			env:  []string{"PYTHONPATH=/some/path"},
			out:  nil,
			err: SkipLanguageSupportError{
				ReasonTag: "not_python3",
				Reason:    "not Python 3",
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result, err := p.LanguageSupport(inject.Process{Envs: d.env, CmdlineLanguage: inject.CmdlineLanguage{Version: d.version}})
			assert.Equal(t, result, d.out)
			assert.Equal(t, err, d.err)
		})
	}
}

// testNodeLanguageSupport checks for two scenarios here, whether or not we haveINPLAT-425
func testNodeLanguageSupport(t *testing.T, fsHasInitializeMJS bool) {
	t.Helper()
	d := t.TempDir()
	tempDir, err := filepath.EvalSymlinks(d)
	require.NoError(t, err)

	dir := filepath.Join(tempDir, "datadog", "apm", "library", "nodejs", "node_modules", "dd-trace")
	require.NoError(t, os.MkdirAll(dir, 0o755))

	if fsHasInitializeMJS {
		require.NoError(t, os.WriteFile(
			filepath.Join(dir, "initialize.mjs"),
			[]byte("hi"),
			os.ModePerm,
		))
	}

	ic := inject.Config{
		DebRpmPackagePath: filepath.Join(tempDir, "datadog", "apm", "library"),
		Logger:            zap.NewNop(),
	}
	n := Node{Config: ic}

	var (
		envRequireJS = fmt.Sprintf("--require %s", filepath.Join(n.InstallationLocation(), nodeInitJS))
		envImportMJS = fmt.Sprintf("--import %s", filepath.Join(n.InstallationLocation(), nodeInitializeMJS))
		envLoaderMJS = fmt.Sprintf("--loader %s", filepath.Join(n.InstallationLocation(), nodeInitializeMJS))

		loader = func(n string) string {
			if !fsHasInitializeMJS {
				return envRequireJS
			}

			return n
		}
	)

	data := []struct {
		name            string
		cmdlineLanguage inject.CmdlineLanguage
		env             []string
		out             []env.Var
	}{
		{
			name: "empty env",
			out:  []env.Var{{Key: "NODE_OPTIONS", Value: envRequireJS}},
		},
		{
			name:            "cmdline parser v20.6.0",
			cmdlineLanguage: inject.CmdlineLanguage{Language: "nodejs", Version: version.Must(version.NewVersion("20.6.0"))},
			out:             []env.Var{{Key: "NODE_OPTIONS", Value: loader(envRequireJS)}},
		},
		{
			name:            "cmdline parser v20.6.0 with ESM",
			cmdlineLanguage: inject.CmdlineLanguage{Language: "nodejs", Version: version.Must(version.NewVersion("20.6.0"))},
			env:             []string{"DD_NODEJS_EXPERIMENTAL_ESM=true"},
			out:             []env.Var{{Key: "NODE_OPTIONS", Value: loader(envImportMJS)}},
		},
		{
			name:            "cmdline parser v20.0.0",
			cmdlineLanguage: inject.CmdlineLanguage{Language: "nodejs", Version: version.Must(version.NewVersion("20.0.0"))},
			out:             []env.Var{{Key: "NODE_OPTIONS", Value: loader(envRequireJS)}},
		},
		{
			name:            "cmdline parser v20.0.0 with ESM",
			cmdlineLanguage: inject.CmdlineLanguage{Language: "nodejs", Version: version.Must(version.NewVersion("20.0.0"))},
			env:             []string{"DD_NODEJS_EXPERIMENTAL_ESM=true"},
			out:             []env.Var{{Key: "NODE_OPTIONS", Value: loader(envLoaderMJS)}},
		},
		{
			name:            "cmdline parser v15.0.0",
			cmdlineLanguage: inject.CmdlineLanguage{Language: "nodejs", Version: version.Must(version.NewVersion("15.0.0"))},
			out:             []env.Var{{Key: "NODE_OPTIONS", Value: loader(envRequireJS)}},
		},
		{
			name: "existing ruby opt",
			env:  []string{"NODE_OPTIONS=--max-old-space-size=4096"},
			out:  []env.Var{{Key: "NODE_OPTIONS", Value: "--max-old-space-size=4096 " + envRequireJS}},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result, _ := n.LanguageSupport(inject.Process{
				Envs:            d.env,
				CmdlineLanguage: d.cmdlineLanguage,
			})
			if diff := cmp.Diff(result, d.out); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_NodejsLanguageSupport(t *testing.T) {
	t.Run("with_mjs", func(t *testing.T) { testNodeLanguageSupport(t, true) })
	t.Run("missing_mjs", func(t *testing.T) { testNodeLanguageSupport(t, false) })
}

func Test_RubyLanguageSupport(t *testing.T) {
	installerBasePath := os.TempDir()
	packageDir := filepath.Join(installerBasePath, "datadog-apm-library-ruby", "stable")
	err := os.MkdirAll(packageDir, 0o755)
	assert.NoError(t, err)
	err = os.WriteFile(filepath.Join(packageDir, "host_inject.rb"), []byte("aaaaaa"), 0o644)
	assert.NoError(t, err)

	ic := inject.Config{
		InstallerPackagePath: installerBasePath,
		Logger:               zap.NewNop(),
	}

	ruby := Ruby{Config: ic}
	location := ruby.InstallationLocation()

	data := []struct {
		name             string
		err              bool
		withInjectorFile bool
		env              []string
		out              []env.Var
	}{
		{
			name:             "empty env",
			env:              []string{},
			withInjectorFile: true,
			out:              []env.Var{{Key: "RUBYOPT", Value: fmt.Sprintf("-r%s/host_inject", location)}},
		},
		{
			name:             "existing ruby opt",
			env:              []string{"RUBYOPT=-W0"},
			withInjectorFile: true,
			out:              []env.Var{{Key: "RUBYOPT", Value: "-r" + filepath.Join(location, "host_inject") + " -W0"}},
		},
		{
			name:             "path set, not prefixed, with another flag",
			env:              []string{"RUBYOPT=" + "-r" + filepath.Join(location, "host_inject") + " -W0"},
			withInjectorFile: true,
			out:              []env.Var{{Key: "RUBYOPT", Value: "-r" + filepath.Join(location, "host_inject") + " -W0"}},
		},
		{
			name:             "path set, not prefixed, with other library and flag",
			env:              []string{"RUBYOPT=" + "-W0 -r/some/other.scriptA -r" + filepath.Join(location, "host_inject")},
			withInjectorFile: true,
			out:              []env.Var{{Key: "RUBYOPT", Value: "-r" + filepath.Join(location, "host_inject") + " -W0 -r/some/other.scriptA"}},
		},
		{
			name:             "path set, prefixed, with other library",
			env:              []string{"RUBYOPT=" + "-r" + filepath.Join(location, "host_inject") + " -r/some/other.scriptB"},
			withInjectorFile: true,
			out:              []env.Var{{Key: "RUBYOPT", Value: "-r" + filepath.Join(location, "host_inject") + " -r/some/other.scriptB"}},
		},
		{
			name:             "path set, not prefixed, between other libraries",
			env:              []string{"RUBYOPT=" + "-r/some/other.scriptC -r" + filepath.Join(location, "host_inject") + " -r/some/other.scriptD"},
			withInjectorFile: true,
			out:              []env.Var{{Key: "RUBYOPT", Value: "-r" + filepath.Join(location, "host_inject") + " -r/some/other.scriptC -r/some/other.scriptD"}},
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result, err := ruby.LanguageSupport(inject.Process{
				Envs: d.env,
			})
			if d.err {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, d.out, result)
		})
	}
}

func Test_PHPLanguageSupport(t *testing.T) {
	installerBasePath := os.TempDir()
	packageDir := filepath.Join(installerBasePath, "datadog-apm-library-php", "stable")
	err := os.MkdirAll(packageDir, 0o755)
	assert.NoError(t, err)
	err = os.WriteFile(filepath.Join(packageDir, "version"), []byte("1.15"), 0o644)
	assert.NoError(t, err)

	ic := inject.Config{
		InstallerPackagePath: installerBasePath,
		Logger:               zap.NewNop(),
	}

	php := PHP{Config: ic}
	iniScanDir := php.InstallationLocation()

	// If the install location doesn't exist skip, this is expected when running locally
	if _, err := os.Stat(iniScanDir); os.IsNotExist(err) {
		t.Skip("PHP installation location not found")
	}
	data := []struct {
		name string
		env  []string
		out  []env.Var
		libc inject.LibC
	}{
		{
			name: "empty env",
			env:  []string{},
			out: []env.Var{
				{Key: "PHP_INI_SCAN_DIR", Value: ":" + iniScanDir + "/linux-gnu/loader"},
				{Key: "DD_LOADER_PACKAGE_PATH", Value: iniScanDir},
			},
			libc: inject.LibC("glibc:2.35"),
		},
		{
			name: "existing php scan dir",
			env: []string{
				"PHP_INI_SCAN_DIR=/some/path",
				"DD_LOADER_PACKAGE_PATH=/some/other/path",
			},
			out: []env.Var{
				{Key: "PHP_INI_SCAN_DIR", Value: "/some/path:" + iniScanDir + "/linux-gnu/loader"},
				{Key: "DD_LOADER_PACKAGE_PATH", Value: iniScanDir},
			},
			libc: inject.LibC("glibc:2.17"),
		},
		{
			name: "existing php scan dir with loader (identical)",
			env: []string{
				"PHP_INI_SCAN_DIR=:" + iniScanDir + "/linux-gnu/loader",
			},
			out: []env.Var{
				{Key: "PHP_INI_SCAN_DIR", Value: ":" + iniScanDir + "/linux-gnu/loader"},
				{Key: "DD_LOADER_PACKAGE_PATH", Value: iniScanDir},
			},
			libc: inject.LibC("glibc:2.17"),
		},
		{
			name: "musl libc",
			env:  []string{},
			out: []env.Var{
				{Key: "PHP_INI_SCAN_DIR", Value: ":" + iniScanDir + "/linux-musl/loader"},
				{Key: "DD_LOADER_PACKAGE_PATH", Value: iniScanDir},
			},
			libc: inject.LibC("musl"),
		},
		{
			name: "old glibc",
			env:  []string{},
			out:  nil,
			libc: inject.LibC("glibc:2.16"),
		},
		{
			name: "unknown libc",
			env:  []string{},
			out:  nil,
			libc: inject.LibC("foo"),
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result, _ := php.LanguageSupport(inject.Process{Envs: d.env, Libc: d.libc})
			if diff := cmp.Diff(result, d.out); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_DotnetCoreCLR(t *testing.T) {
	data := []struct {
		name    string
		version string
		il      string
		os      string
		libc    string
		arch    string
		res     string
		err     error
	}{
		{
			name:    "bad version",
			version: "fadslkfsdl",
			os:      "linux",
			libc:    "musl",
			arch:    "x64",
			err:     fmt.Errorf("invalid .NET version: fadslkfsdl"),
		},
		{
			name:    "pre-2.56.0 musl arm64 (unsupported)",
			version: "2.55.10",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "arm64",
			err:     fmt.Errorf("unsupported .NET architecture"),
		},
		{
			name:    "post-2.56.0 musl arm64 (unsupported)",
			version: "2.56.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "arm64",
			err:     fmt.Errorf("unsupported .NET architecture"),
		},
		{
			name:    "pre-2.56.0 musl amd64",
			version: "2.55.10",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "x64",
			res:     "/some/path/Datadog.Trace.ClrProfiler.Native.so",
		},
		{
			name:    "post-2.56.0 musl amd64",
			version: "2.56.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "x64",
			res:     "/some/path/linux-musl-x64/Datadog.Trace.ClrProfiler.Native.so",
		},
		{
			name:    "pre-2.56.0 glibc amd64",
			version: "2.55.10",
			il:      "/some/path",
			os:      "linux",
			libc:    "glibc",
			arch:    "x64",
			res:     "/some/path/Datadog.Trace.ClrProfiler.Native.so",
		},
		{
			name:    "post-2.56.0 glibc arm64",
			version: "2.60.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "glibc",
			arch:    "arm64",
			res:     "/some/path/linux-arm64/Datadog.Trace.ClrProfiler.Native.so",
		},
		{
			name:    "post-3.0 glibc amd64",
			version: "3.5.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "glibc",
			arch:    "x64",
			res:     "/some/path/Datadog.Trace.ClrProfiler.Native.so",
		},
		{
			name:    "post-3.0 musl amd64",
			version: "3.5.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "x64",
			res:     "/some/path/Datadog.Trace.ClrProfiler.Native.so",
		},
		{
			name:    "post-3.0 (pre-3.2) musl arm64 (unsupported)",
			version: "3.1.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "arm64",
			err:     fmt.Errorf("unsupported .NET architecture"),
		},
		{
			name:    "post-3.2 musl arm64",
			version: "3.5.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "arm64",
			res:     "/some/path/Datadog.Trace.ClrProfiler.Native.so",
		},
		{
			name:    "Missing version (assume root folder)",
			version: "",
			il:      "/some/path",
			os:      "linux",
			libc:    "glibc",
			arch:    "x64",
			res:     "/some/path/Datadog.Trace.ClrProfiler.Native.so",
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			res, err := dotNetCoreCLRProfilerPath(DotNetCoreEnvironmentInfo{
				LibVersion:           d.version,
				InstallationLocation: d.il,
				OS:                   d.os,
				Libc:                 d.libc,
				Arch:                 d.arch,
			})
			assert.Equal(t, d.err, err)
			assert.Equal(t, d.res, res)
		})
	}
}

func Test_DotnetCoreLdPreload(t *testing.T) {
	data := []struct {
		name    string
		version string
		il      string
		os      string
		libc    string
		arch    string
		res     string
		err     error
	}{
		{
			name:    "bad version",
			version: "fadslkfsdl",
			os:      "linux",
			libc:    "musl",
			arch:    "x64",
			res:     "",
		},
		{
			name:    "pre-2.56.0 musl arm64 (unsupported)",
			version: "2.55.10",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "arm64",
			res:     "",
		},
		{
			name:    "post-2.56.0 musl arm64 (unsupported)",
			version: "2.59.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "arm64",
			res:     "",
		},
		{
			name:    "post-3.0 (pre-3.2) musl arm64 (unsupported)",
			version: "3.1.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "arm64",
			res:     "",
		},
		{
			name:    "post-3.2 musl arm64",
			version: "3.5.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "arm64",
			res:     "/some/path/continuousprofiler/Datadog.Linux.ApiWrapper.x64.so",
		},
		{
			name:    "pre-2.56.0 musl amd64 (unsupported)",
			version: "2.55.10",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "x64",
			res:     "",
		},
		{
			name:    "post-2.56.0 musl amd64 (unsupported)",
			version: "2.56.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "x64",
			res:     "",
		},
		{
			name:    "post-3.0.0 musl amd64",
			version: "3.0.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "x64",
			res:     "/some/path/continuousprofiler/Datadog.Linux.ApiWrapper.x64.so",
		},
		{
			name:    "pre-2.56.0 glibc amd64 (unsupported)",
			version: "2.55.10",
			il:      "/some/path",
			os:      "linux",
			libc:    "glibc",
			arch:    "x64",
			res:     "",
		},
		{
			name:    "post-2.56.0 glibc arm64 (unsupported)",
			version: "2.60.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "glibc",
			arch:    "arm64",
			res:     "",
		},
		{
			name:    "post-3.0 glibc amd64",
			version: "3.5.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "glibc",
			arch:    "x64",
			res:     "/some/path/continuousprofiler/Datadog.Linux.ApiWrapper.x64.so",
		},
		{
			name:    "post-3.0 musl amd64",
			version: "3.5.0",
			il:      "/some/path",
			os:      "linux",
			libc:    "musl",
			arch:    "x64",
			res:     "/some/path/continuousprofiler/Datadog.Linux.ApiWrapper.x64.so",
		},
		{
			name:    "Missing version (unsupported)",
			version: "",
			il:      "/some/path",
			os:      "linux",
			libc:    "glibc",
			arch:    "x64",
			res:     "",
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			res := dotNetCoreLdPreloadPath(DotNetCoreEnvironmentInfo{
				LibVersion:           d.version,
				InstallationLocation: d.il,
				OS:                   d.os,
				Libc:                 d.libc,
				Arch:                 d.arch,
			})
			assert.Equal(t, d.res, res)
		})
	}
}

func TestInstallerInstallationLocation(t *testing.T) {
	tempDir := t.TempDir()
	err := os.MkdirAll(filepath.Join(tempDir, "datadog-apm-library-java", "0.0.1"), 0o755)
	assert.NoError(t, err)
	err = os.WriteFile(filepath.Join(tempDir, "datadog-apm-library-java", "0.0.1", "dd-java-agent.jar"), []byte("test"), 0o644)
	assert.NoError(t, err)
	err = os.MkdirAll(filepath.Join(tempDir, "datadog-apm-library-java", "0.0.2"), 0o755)
	assert.NoError(t, err)
	err = os.WriteFile(filepath.Join(tempDir, "datadog-apm-library-java", "0.0.2", "dd-java-agent.jar"), []byte("test"), 0o644)
	assert.NoError(t, err)

	// tmpdir may be symlinked
	resolvedTmpDir, err := filepath.EvalSymlinks(tempDir)
	assert.NoError(t, err)

	// Symlink to stable
	err = os.Symlink(filepath.Join(tempDir, "datadog-apm-library-java", "0.0.1"), filepath.Join(tempDir, "datadog-apm-library-java", "stable"))
	assert.NoError(t, err)
	installLocationStable, err := inject.FindUpdaterInstallationLocation(tempDir, "datadog-apm-library-java", "dd-java-agent.jar")
	assert.NoError(t, err)
	assert.Equal(t, filepath.Join(resolvedTmpDir, "datadog-apm-library-java", "0.0.1"), installLocationStable)

	// Symlink to experiment takes priority
	err = os.Symlink(filepath.Join(tempDir, "datadog-apm-library-java", "0.0.2"), filepath.Join(tempDir, "datadog-apm-library-java", "experiment"))
	assert.NoError(t, err)
	installLocationExperiment, err := inject.FindUpdaterInstallationLocation(tempDir, "datadog-apm-library-java", "dd-java-agent.jar")
	assert.NoError(t, err)
	assert.Equal(t, filepath.Join(resolvedTmpDir, "datadog-apm-library-java", "0.0.2"), installLocationExperiment)

	// Experiment symlinked to stable
	err = os.Remove(filepath.Join(tempDir, "datadog-apm-library-java", "experiment"))
	assert.NoError(t, err)
	err = os.Symlink(filepath.Join(tempDir, "datadog-apm-library-java", "stable"), filepath.Join(tempDir, "datadog-apm-library-java", "experiment"))
	assert.NoError(t, err)
	installLocationExperiment, err = inject.FindUpdaterInstallationLocation(tempDir, "datadog-apm-library-java", "dd-java-agent.jar")
	assert.NoError(t, err)
	assert.Equal(t, filepath.Join(resolvedTmpDir, "datadog-apm-library-java", "0.0.1"), installLocationExperiment)
}
