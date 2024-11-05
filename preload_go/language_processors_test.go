package preload_go

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/datadog/preload_go/libraryrequirements"

	"github.com/stretchr/testify/assert"

	"go.uber.org/zap"

	"github.com/google/go-cmp/cmp"
)

func Test_LangPanics(t *testing.T) {
	logger := zap.NewNop()
	ic := InjectConfig{}
	for _, p := range []LangProcessor{
		DotNet{logger, ic},
		Python{logger, ic},
		Java{logger, ic},
		Ruby{logger, ic},
		Node{logger, ic},
		PHP{logger, ic},
	} {
		t.Run(p.Name(), func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Ignore() should not panic")
				}
			}()

			_ = p.Ignore(nil, nil, IgnoredArguments{}, func(string) (io.ReadCloser, bool) {
				return nil, false
			})

		})
	}
}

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

func TestBuildPackJava_Match(t *testing.T) {
	bpj := BuildPackJava{Java{logger: zap.NewNop()}}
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
	ic := InjectConfig{DebRpmPackagePath: "/opt/datadog/apm/library"}
	bpj := BuildPackJava{Java{logger: zap.NewNop(), ic: ic}}
	env, _ := bpj.LanguageSupport(ProcessInfo{Envs: []string{}})
	if diff := cmp.Diff(env, []string{
		"JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\"",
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

func TestPHPScript_Match(t *testing.T) {
	ps := PHPScript{}
	data := []struct {
		name   string
		inFile string
		match  bool
	}{
		{
			name:   "gunicorn",
			inFile: "testdata/match/gunicorn",
			match:  false,
		},
		{
			name:   "tiny",
			inFile: "testdata/match/python_script",
			match:  false,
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
		{
			name:   "php",
			inFile: "testdata/match/php_script",
			match:  true,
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
	bpj := Java{logger: zap.NewNop()}
	data := []struct {
		name              string
		cmd               string
		args              []string
		java_ignored_args []string
		result            IgnoreType
	}{
		{
			name:              "match_ignore_builtIn",
			cmd:               "/usr/local/bin/java",
			args:              []string{"java", "-version"},
			java_ignored_args: []string{},
			result:            IgnoreTypeBuiltinArg,
		},
		{
			name:              "match_nothing",
			cmd:               "/usr/local/bin/java",
			args:              []string{"java", "-jar", "Foo.jar"},
			java_ignored_args: []string{},
			result:            IgnoreTypeNone,
		},
		{
			name:              "match_ignore_by_user_args",
			cmd:               "/usr/local/bin/java",
			args:              []string{"java", "-DTEST=1", "-jar", "Foo.jar"},
			java_ignored_args: []string{"-DTEST=2", "-DTEST=1"},
			result:            IgnoreTypeUserArg,
		},
		{
			name:              "match_nothing_by_user_args",
			cmd:               "/usr/local/bin/java",
			args:              []string{"java", "-DTEST=1", "-jar", "Foo.jar"},
			java_ignored_args: []string{"-DTEST=2", "-DTEST=11"},
			result:            IgnoreTypeNone,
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
		result            IgnoreType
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
			name:              "match_arg_ignore_by_user",
			cmd:               "dotnet",
			args:              []string{"dotnet", "run", "--", "-p", "build"},
			dotnetIgnoredArgs: []string{"build"},
			result:            IgnoreTypeUserArg,
		},
		{
			name:              "no_match_arg_ignore_by_user",
			cmd:               "dotnet",
			args:              []string{"dotnet", "run", "--", "-p", "build"},
			dotnetIgnoredArgs: []string{"builds"},
			result:            IgnoreTypeNone,
		},
		{
			name:              "match_arg_ignore_by_user2",
			cmd:               "dotnet",
			args:              []string{"dotnet", "run", "--", "-p", "/Users/user/Pictures"},
			dotnetIgnoredArgs: []string{"/Users/user/Pictures"},
			result:            IgnoreTypeUserArg,
		},
		{
			name:              "match_arg_ignore_by_user3",
			cmd:               "dotnet",
			args:              []string{"dotnet", "run", "/MySetting:SomeValue=123"},
			dotnetIgnoredArgs: []string{"/MySetting:SomeValue=123"},
			result:            IgnoreTypeUserArg,
		},
		{
			name:      "no_ignore_binary_dll",
			cmd:       "is_dot_net",
			args:      []string{"is_dot_net"},
			directory: "binary_dll",
			result:    IgnoreTypeNone,
		},
		{
			name:      "ignore_binary_dll_instrumented",
			cmd:       "is_dot_net",
			args:      []string{"is_dot_net"},
			directory: "binary_dll_instrumented",
			result:    IgnoreTypeAlreadyInstrumented,
		},
		{
			name:      "ignore_binary_dll_instrumented_dd",
			cmd:       "is_dot_net",
			args:      []string{"is_dot_net"},
			directory: "binary_dll_instrumented_dd",
			result:    IgnoreTypeAlreadyInstrumented,
		},
		{
			name:      "no_ignore_binary_only",
			cmd:       "is_dot_net",
			args:      []string{"is_dot_net"},
			directory: "binary_only",
			result:    IgnoreTypeNone,
		},
		{
			name:      "ignore_binary_only_instrumented",
			cmd:       "is_dot_net_instrumented",
			args:      []string{"is_dot_net_instrumented"},
			directory: "binary_only_instrumented",
			result:    IgnoreTypeAlreadyInstrumented,
		},
		{
			name:      "no_ignore_dotnet_launcher",
			cmd:       "dotnet",
			args:      []string{"dotnet", "is_dot_net.dll"},
			directory: "dotnet_launcher",
			result:    IgnoreTypeNone,
		},
		{
			name:      "ignore_dotnet_launcher_instrumented",
			cmd:       "dotnet",
			args:      []string{"dotnet", "is_dot_net.dll"},
			directory: "dotnet_launcher_instrumented",
			result:    IgnoreTypeAlreadyInstrumented,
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
		result              IgnoreType
	}{
		{
			name:   "match_nothing",
			cmd:    "python",
			args:   []string{"python", "-c", "print('Real Python')"},
			result: IgnoreTypeNone,
		},
		{
			name:                "match_ignore",
			cmd:                 "python",
			args:                []string{"python", "myscript.py", "arg1", "arg2", "arg3"},
			python_ignored_args: []string{"arg1", "arg33", "arg55"},
			result:              IgnoreTypeUserArg,
		},
		{
			name:                "match_ignore_python2",
			cmd:                 "python2",
			args:                []string{"python2", "myscript.py", "arg1", "arg2", "arg3"},
			python_ignored_args: []string{"arg1", "arg33", "arg55"},
			result:              IgnoreTypeUserArg,
		},
		{
			name:                "match_ignore_python3",
			cmd:                 "python3",
			args:                []string{"python3", "myscript.py", "arg1", "arg2", "arg3"},
			python_ignored_args: []string{"arg1", "arg33", "arg55"},
			result:              IgnoreTypeUserArg,
		},
		{
			name:                "match_nothing_by_user",
			cmd:                 "python",
			args:                []string{"python", "myscript.py", "arg1", "arg2", "arg3"},
			python_ignored_args: []string{"arg11", "arg33", "arg55"},
			result:              IgnoreTypeNone,
		},
		{
			name:                "match_ignore_2",
			cmd:                 "python",
			args:                []string{"python", "myscript.py", "--help"},
			python_ignored_args: []string{"--help"},
			result:              IgnoreTypeUserArg,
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
			result := bpj.Ignore(d.args, []string{""}, IgnoredArguments{Python: d.python_ignored_args}, stubFindFile)
			if diff := cmp.Diff(result, d.result); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestIgnoreNodejs(t *testing.T) {
	bpj := Node{logger: zap.NewNop()}
	data := []struct {
		name              string
		cmd               string
		args              []string
		node_ignored_args []string
		result            IgnoreType
	}{
		{
			name:   "match_nothing",
			cmd:    "node",
			args:   []string{"node", "example.js", "-a", "-b", "-c"},
			result: IgnoreTypeNone,
		},
		{
			name:              "match_ignore_by_user",
			cmd:               "node",
			args:              []string{"node", "example.js", "-a", "-b", "-c"},
			node_ignored_args: []string{"-c"},
			result:            IgnoreTypeUserArg,
		},
		{
			name:              "match_ignore_by_user_2",
			cmd:               "node",
			args:              []string{"node", "example.js", "-a", "-b", "-c"},
			node_ignored_args: []string{"-a", "-b", "-c", "-d"},
			result:            IgnoreTypeUserArg,
		},
		{
			name:              "match_nothing_by_user",
			cmd:               "node",
			args:              []string{"node", "example.js", "-a", "-b", "-c"},
			node_ignored_args: []string{"-w", "-x", "-y", "-z"},
			result:            IgnoreTypeNone,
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
	bpj := Ruby{logger: zap.NewNop()}
	data := []struct {
		name              string
		cmd               string
		args              []string
		ruby_ignored_args []string
		result            IgnoreType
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
			name:              "match_ignore_by_user",
			cmd:               "ruby",
			args:              []string{"ruby", "my_cat.rb", "test1", "test2"},
			ruby_ignored_args: []string{"test2"},
			result:            IgnoreTypeUserArg,
		},
		{
			name:              "match_nothing_by_user",
			cmd:               "ruby",
			args:              []string{"ruby", "my_cat.rb", "test1", "test2"},
			ruby_ignored_args: []string{"test22"},
			result:            IgnoreTypeNone,
		},

		{
			name:              "match_ignore_by_user_1",
			cmd:               "ruby",
			args:              []string{"ruby", "names.rb", "--name", "pepe"},
			ruby_ignored_args: []string{"--name"},
			result:            IgnoreTypeUserArg,
		},
		{
			name:              "match_bundle_nothing",
			cmd:               "bundle",
			args:              []string{"bundle", "config", "build.pg", "--with-pg-config=/path/to/pg_config"},
			ruby_ignored_args: []string{"test2"},
			result:            IgnoreTypeNone,
		},
		{
			name:              "match_bundle_ignore",
			cmd:               "bundle",
			args:              []string{"bundle", "config", "build.pg", "--with-pg-config=/path/to/pg_config"},
			ruby_ignored_args: []string{"--with-pg-config=/path/to/pg_config"},
			result:            IgnoreTypeUserArg,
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

func TestIgnorePHP(t *testing.T) {
	bpj := PHP{}
	data := []struct {
		name             string
		cmd              string
		args             []string
		php_ignored_args []string
		result           IgnoreType
	}{
		{
			name:   "match_nothing",
			cmd:    "php",
			args:   []string{"php", "-r", "echo 'hello';"},
			result: IgnoreTypeNone,
		},
		{
			name:             "match_ignore",
			cmd:              "php",
			args:             []string{"php", "myscript.php", "arg1", "arg2", "arg3"},
			php_ignored_args: []string{"arg1", "arg33", "arg55"},
			result:           IgnoreTypeUserArg,
		},
		{
			name:             "match_ignore_php7",
			cmd:              "php7",
			args:             []string{"php7", "myscript.php", "arg1", "arg2", "arg3"},
			php_ignored_args: []string{"arg1", "arg33", "arg55"},
			result:           IgnoreTypeUserArg,
		},
		{
			name:             "match_ignore_php8",
			cmd:              "php8",
			args:             []string{"php8", "myscript.php", "arg1", "arg2", "arg3"},
			php_ignored_args: []string{"arg1", "arg33", "arg55"},
			result:           IgnoreTypeUserArg,
		},
		{
			name:             "match_nothing_by_user",
			cmd:              "php",
			args:             []string{"php", "myscript.php", "arg1", "arg2", "arg3"},
			php_ignored_args: []string{"arg11", "arg33", "arg55"},
			result:           IgnoreTypeNone,
		},
		{
			name:             "match_ignore_2",
			cmd:              "php",
			args:             []string{"php", "myscript.php", "--help"},
			php_ignored_args: []string{"--help"},
			result:           IgnoreTypeUserArg,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := bpj.Ignore(d.args, []string{""}, IgnoredArguments{PHP: d.php_ignored_args}, stubFindFile)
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
	n := Node{logger: zap.NewNop()}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := n.Ignore(nil, d.env, IgnoredArguments{}, stubFindFile)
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
		toMerge []envValMerge
		result  []string
		err     error
	}{
		{
			name:    "empty",
			envs:    []string{},
			toMerge: []envValMerge{},
			result:  []string{},
		},
		{
			name: "single merge",
			envs: []string{"FOO=BAR", "OTHER=VAL"},
			toMerge: []envValMerge{
				{
					Name: "FOO",
					Val:  "BAZ",
					Sep:  ":",
				},
			},
			result: []string{"FOO=BAR:BAZ"},
		},
		{
			name: "double merge",
			envs: []string{"FOO=BAR", "OTHER=VAL"},
			toMerge: []envValMerge{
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
			result: []string{"FOO=BAR:BAZ", "OTHER=VAL,VAL2"},
		},
		{
			name: "repeat value",
			envs: []string{"FOO=BAR", "FOO=BAZ"},
			toMerge: []envValMerge{
				{
					Name: "FOO",
					Val:  "ZAP",
					Sep:  ":",
				},
			},
			result: []string{"FOO=BAR:ZAP", "FOO=BAZ:ZAP"},
		},
		{
			name: "replace value",
			envs: []string{"FOO=BAR"},
			toMerge: []envValMerge{
				{
					Name:    "FOO",
					Val:     "ZAP",
					Replace: true,
				},
			},
			result: []string{"FOO=ZAP"},
		},
		{
			name: "replace value multi",
			envs: []string{"FOO=BAR", "FOO=BAZ"},
			toMerge: []envValMerge{
				{
					Name:    "FOO",
					Val:     "ZAP",
					Replace: true,
				},
			},
			result: []string{"FOO=ZAP"},
		},
		{
			name: "val too long",
			envs: []string{"FOO=BAR"},
			toMerge: []envValMerge{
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
			toMerge: []envValMerge{
				{
					Name:    "FOO",
					Val:     "BAZ",
					Sep:     ":",
					Prepend: true,
				},
			},
			result: []string{"FOO=BAZ:BAR"},
		},
		{
			name: "double merge prepend",
			envs: []string{"FOO=BAR", "OTHER=VAL"},
			toMerge: []envValMerge{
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
			result: []string{"FOO=BAZ:BAR", "OTHER=VAL2,VAL"},
		},
		{
			name: "double merge mixed prepend",
			envs: []string{"FOO=BAR", "OTHER=VAL"},
			toMerge: []envValMerge{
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
			result: []string{"FOO=BAZ:BAR", "OTHER=VAL,VAL2"},
		},
		{
			name: "repeat value prepend",
			envs: []string{"FOO=BAR", "FOO=BAZ"},
			toMerge: []envValMerge{
				{
					Name:    "FOO",
					Val:     "ZAP",
					Sep:     ":",
					Prepend: true,
				},
			},
			result: []string{"FOO=ZAP:BAR", "FOO=ZAP:BAZ"},
		},
		{
			name: "replace value prepend",
			envs: []string{"FOO=BAR"},
			toMerge: []envValMerge{
				{
					Name:    "FOO",
					Val:     "ZAP",
					Replace: true,
					Prepend: true,
				},
			},
			result: []string{"FOO=ZAP"},
		},
		{
			name: "replace value multi prepend",
			envs: []string{"FOO=BAR", "FOO=BAZ"},
			toMerge: []envValMerge{
				{
					Name:    "FOO",
					Val:     "ZAP",
					Replace: true,
					Prepend: true,
				},
			},
			result: []string{"FOO=ZAP"},
		},
		{
			name: "val too long prepend",
			envs: []string{"FOO=BAR"},
			toMerge: []envValMerge{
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
			result, err := mergedEnvVars(d.envs, d.toMerge)
			if err != nil {
				if d.err == nil {
					t.Errorf("unexpected error: %v", err)
				}
				if d.err.Error() != err.Error() {
					t.Errorf("expected error %v, got %v", d.err, err)
				}
			}
			if diff := cmp.Diff(result, d.result); diff != "" {
				t.Error(diff)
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
		{
			name: "spawned websphere",
			args: []string{
				"/opt/IBM/WebSphere/AppServer/java/8.0/bin/java", "-Dosgi.install.area=/opt/IBM/WebSphere/AppServer", "-Dwas.status.socket=45195", "-Dosgi.configuration.area=/opt/IBM/WebSphere/AppServer/profiles/AppSrv01/servers/server1/configuration", "-Djava.awt.headless=true", "-Dosgi.framework.extensions=com.ibm.cds,com.ibm.ws.eclipse.adaptors", "-Xshareclasses:name=webspherev9_8.0_64_%g,nonFatal", "-Dcom.ibm.xtq.processor.overrideSecureProcessing=true", "-Xcheck:dump", "-Djava.security.properties=/opt/IBM/WebSphere/AppServer/properties/java.security", "-Djava.security.policy=/opt/IBM/WebSphere/AppServer/properties/java.policy", "-Dcom.ibm.CORBA.ORBPropertyFilePath=/opt/IBM/WebSphere/AppServer/properties", "-Xbootclasspath/p:/opt/IBM/WebSphere/AppServer/java/8.0/jre/lib/ibmorb.jar", "-classpath", "/opt/IBM/WebSphere/AppServer/profiles/AppSrv01/properties:/opt/IBM/WebSphere/AppServer/properties:/opt/IBM/WebSphere/AppServer/lib/startup.jar:/opt/IBM/WebSphere/AppServer/lib/bootstrap.jar:/opt/IBM/WebSphere/AppServer/lib/lmproxy.jar:/opt/IBM/WebSphere/AppServer/lib/urlprotocols.jar:/opt/IBM/WebSphere/AppServer/deploytool/itp/batchboot.jar:/opt/IBM/WebSphere/AppServer/deploytool/itp/batch2.jar:/opt/IBM/WebSphere/AppServer/java/8.0/lib/tools.jar", "-Dibm.websphere.internalClassAccessMode=allow", "-verbose:gc", "-Xverbosegclog:/opt/IBM/WebSphere/AppServer/profiles/AppSrv01/logs/server1/verbosegc.%seq.log,10,7000", "-Xms50m", "-Xmx1962m", "-Xcompressedrefs", "-Xscmaxaot12M", "-Xscmx90M", "-Dws.ext.dirs=/opt/IBM/WebSphere/AppServer/java/8.0/lib:/opt/IBM/WebSphere/AppServer/profiles/AppSrv01/classes:/opt/IBM/WebSphere/AppServer/classes:/opt/IBM/WebSphere/AppServer/lib:/opt/IBM/WebSphere/AppServer/installedChannels:/opt/IBM/WebSphere/AppServer/lib/ext:/opt/IBM/WebSphere/AppServer/web/help:/opt/IBM/WebSphere/AppServer/deploytool/itp/plugins/com.ibm.etools.ejbdeploy/runtime", "-Dderby.system.home=/opt/IBM/WebSphere/AppServer/derby", "-Dcom.ibm.itp.location=/opt/IBM/WebSphere/AppServer/bin", "-Djava.util.logging.configureByServer=true", "-Duser.install.root=/opt/IBM/WebSphere/AppServer/profiles/AppSrv01", "-Djava.ext.dirs=/opt/IBM/WebSphere/AppServer/tivoli/tam:/opt/IBM/WebSphere/AppServer/javaext:/opt/IBM/WebSphere/AppServer/java/8.0/jre/lib/ext", "-Djavax.management.builder.initial=com.ibm.ws.management.PlatformMBeanServerBuilder", "-Dpython.cachedir=/opt/IBM/WebSphere/AppServer/profiles/AppSrv01/temp/cachedir", "-Dwas.install.root=/opt/IBM/WebSphere/AppServer", "-Djava.util.logging.manager=com.ibm.ws.bootstrap.WsLogManager", "-Dserver.root=/opt/IBM/WebSphere/AppServer/profiles/AppSrv01", "-Dcom.ibm.security.jgss.debug=off", "-Dcom.ibm.security.krb5.Krb5Debug=off", "-Djava.util.prefs.userRoot=/home/was/", "-Xnoloa", "-Djava.library.path=/opt/IBM/WebSphere/AppServer/lib/native/linux/x86_64/:/opt/IBM/WebSphere/AppServer/java/8.0/jre/lib/amd64/compressedrefs:/opt/IBM/WebSphere/AppServer/java/8.0/jre/lib/amd64:/opt/IBM/WebSphere/AppServer/bin:/opt/IBM/WebSphere/AppServer/nulldllsdir:/usr/lib64:/usr/lib:", "-Djava.endorsed.dirs=/opt/IBM/WebSphere/AppServer/endorsed_apis:/opt/IBM/WebSphere/AppServer/java/8.0/jre/lib/endorsed", "-Djava.security.auth.login.config=/opt/IBM/WebSphere/AppServer/profiles/AppSrv01/properties/wsjaas.conf", "-Djava.security.policy=/opt/IBM/WebSphere/AppServer/profiles/AppSrv01/properties/server.policy", "com.ibm.wsspi.bootstrap.WSPreLauncher", "-nosplash", "-application", "com.ibm.ws.bootstrap.WSLauncher", "com.ibm.ws.runtime.WsServer", "/opt/IBM/WebSphere/AppServer/profiles/AppSrv01/config", "DefaultCell01", "DefaultNode01", "server1",
			},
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

func TestPython_Match(t *testing.T) {
	data := []struct {
		name     string
		execName string
		args     []string
		envs     []string
		result   bool
	}{
		{
			name:     "python",
			execName: "python",
			result:   true,
		},
		{
			name:     "not python",
			execName: "java",
			result:   false,
		},
		{
			name:     "python full path",
			execName: "/usr/bin/python",
			result:   true,
		},
		{
			name:     "python full path with major",
			execName: "/usr/bin/python3",
			result:   true,
		},
		{
			name:     "python full path with major/minor",
			execName: "/usr/bin/python3.10",
			result:   true,
		},
		{
			name:     "platform-python full path with major/minor",
			execName: "/usr/bin/platform-python3.11",
			result:   true,
		},
		{
			name:     "python postfix",
			execName: "/usr/bin/something_python",
			result:   false,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := Python{}.Match(ConfigProps{}, ProcessInfo{
				FileName: d.execName,
				Args:     d.args,
				Envs:     d.envs,
			})
			if result != d.result {
				t.Error("expected", d.result, "got", result)
			}
		})
	}
}

func TestRuby_Match(t *testing.T) {
	data := []struct {
		name     string
		execName string
		args     []string
		envs     []string
		result   bool
	}{
		{
			name:     "ruby",
			execName: "ruby",
			result:   true,
		},
		{
			name:     "not ruby",
			execName: "python",
			result:   false,
		},
		{
			name:     "ruby full path",
			execName: "/usr/bin/ruby",
			result:   true,
		},
		{
			name:     "ruby full path with major",
			execName: "/usr/bin/ruby2",
			result:   true,
		},
		{
			name:     "ruby full path with major/minor",
			execName: "/usr/bin/ruby2.6",
			result:   true,
		},
		{
			name:     "ruby postfix",
			execName: "/usr/bin/something_ruby",
			result:   false,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := Ruby{}.Match(ConfigProps{}, ProcessInfo{
				FileName: d.execName,
				Args:     d.args,
				Envs:     d.envs,
			})
			if result != d.result {
				t.Error("expected", d.result, "got", result)
			}
		})
	}
}

func TestPHP_Match(t *testing.T) {
	data := []struct {
		name     string
		execName string
		args     []string
		envs     []string
		result   bool
	}{
		{
			name:     "php",
			execName: "php",
			result:   true,
		},
		{
			name:     "not php",
			execName: "python",
			result:   false,
		},
		{
			name:     "php full path",
			execName: "/usr/bin/php",
			result:   true,
		},
		{
			name:     "php full path with major",
			execName: "/usr/bin/php8",
			result:   true,
		},
		{
			name:     "php full path with major/minor",
			execName: "/usr/bin/php8.3",
			result:   true,
		},
		{
			name:     "php postfix",
			execName: "/usr/bin/something_php",
			result:   false,
		},
		{
			name:     "php apache",
			execName: "/usr/bin/apache",
			result:   true,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := PHP{}.Match(ConfigProps{}, ProcessInfo{
				FileName: d.execName,
				Args:     d.args,
				Envs:     d.envs,
			})
			if result != d.result {
				t.Error("expected", d.result, "got", result)
			}
		})
	}
}

func Test_JavaLanguageSupport(t *testing.T) {
	ic := InjectConfig{DebRpmPackagePath: os.TempDir()}
	j := Java{logger: zap.NewNop(), ic: ic}
	agentOpt := fmt.Sprintf("-javaagent:%s/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %%p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %%p\"", j.InstallationLocation())
	data := []struct {
		name string
		env  []string
		out  []string
		err  error
	}{
		{
			name: "empty env",
			env:  []string{},
			out: []string{
				fmt.Sprintf("JAVA_TOOL_OPTIONS=%s", agentOpt),
			},
		},
		{
			name: "existing java tool options",
			env: []string{
				"JAVA_TOOL_OPTIONS=-agentlib:hprof",
			},
			out: []string{
				fmt.Sprintf("JAVA_TOOL_OPTIONS=-agentlib:hprof %s", agentOpt),
			},
		},
		{
			name: "existing java tool options too long",
			env: []string{
				"JAVA_TOOL_OPTIONS=" + strings.Repeat("a", 1024),
			},
			out: nil,
			err: fmt.Errorf("env var JAVA_TOOL_OPTIONS is too long to merge"),
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result, err := j.LanguageSupport(ProcessInfo{Envs: d.env})
			if err != nil {
				if d.err == nil {
					t.Errorf("unexpected error: %v", err)
				}
				if d.err.Error() != err.Error() {
					t.Errorf("expected error %v, got %v", d.err, err)
				}
			}
			if diff := cmp.Diff(result, d.out); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_PythonLanguageSupport(t *testing.T) {
	ic := InjectConfig{InstallerPackagePath: os.TempDir()}
	p := Python{logger: zap.NewNop(), ic: ic}
	pyPath := p.InstallationLocation()
	data := []struct {
		name string
		env  []string
		out  []string
	}{
		{
			name: "empty env",
			env:  []string{},
			out: []string{
				fmt.Sprintf("PYTHONPATH=%s", pyPath),
			},
		},
		{
			name: "existing python path",
			env: []string{
				"PYTHONPATH=/some/path",
			},
			out: []string{
				fmt.Sprintf("PYTHONPATH=/some/path:%s", pyPath),
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result, _ := p.LanguageSupport(ProcessInfo{Envs: d.env})
			if diff := cmp.Diff(result, d.out); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_NodejsLanguageSupport(t *testing.T) {
	ic := InjectConfig{InstallerPackagePath: os.TempDir()}
	n := Node{logger: zap.NewNop(), ic: ic}
	envVal := fmt.Sprintf("--require %s", strings.TrimSuffix(filepath.Join(n.InstallationLocation(), nodeInitJS), ".js"))
	data := []struct {
		name string
		env  []string
		out  []string
	}{
		{
			name: "empty env",
			env:  []string{},
			out: []string{
				fmt.Sprintf("NODE_OPTIONS=%s", envVal),
			},
		},
		{
			name: "existing ruby opt",
			env: []string{
				"NODE_OPTIONS=--max-old-space-size=4096",
			},
			out: []string{
				"NODE_OPTIONS=--max-old-space-size=4096 " + envVal,
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result, _ := n.LanguageSupport(ProcessInfo{Envs: d.env})
			if diff := cmp.Diff(result, d.out); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_RubyLanguageSupport(t *testing.T) {
	ic := InjectConfig{InstallerPackagePath: os.TempDir()}
	ruby := Ruby{logger: zap.NewNop(), ic: ic}
	location := ruby.InstallationLocation()
	data := []struct {
		name           string
		injectorAtPath string
		err            bool
		env            []string
		out            []string
	}{
		{
			name:           "empty env",
			env:            []string{},
			injectorAtPath: "host_inject.rb",
			out: []string{
				fmt.Sprintf("RUBYOPT=-r%s/host_inject", location),
			},
		},
		{
			name:           "existing ruby opt",
			env:            []string{"RUBYOPT=-W0"},
			injectorAtPath: "host_inject.rb",
			out: []string{
				fmt.Sprintf("RUBYOPT=-W0 -r%s/host_inject", location),
			},
		},
		{
			name: "non-existent path",
			err:  true,
		},
		{
			name:           "can find file in auto_inject",
			injectorAtPath: "auto_inject.rb",
			out: []string{
				fmt.Sprintf("RUBYOPT=-r%s/auto_inject", location),
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result, err := ruby.LanguageSupport(ProcessInfo{
				Envs: d.env,
				FindFile: func(path string) (io.ReadCloser, bool) {
					if atPath := location + "/" + d.injectorAtPath; path == atPath {
						return io.NopCloser(strings.NewReader("exists")), true
					}

					return nil, false
				},
			})
			if d.err {
				if err == nil {
					t.Error("expected error")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if diff := cmp.Diff(result, d.out); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_PHPLanguageSupport(t *testing.T) {
	ic := InjectConfig{InstallerPackagePath: os.TempDir()}
	php := PHP{logger: zap.NewNop(), ic: ic}
	iniScanDir := php.InstallationLocation()
	// If the install location doesn't exist skip, this is expected when running locally
	if _, err := os.Stat(iniScanDir); os.IsNotExist(err) {
		t.Skip("PHP installation location not found")
	}
	data := []struct {
		name string
		env  []string
		out  []string
		libc libraryrequirements.LibC
	}{
		{
			name: "empty env",
			env:  []string{},
			out: []string{
				"PHP_INI_SCAN_DIR=:" + iniScanDir + "/linux-gnu/loader",
				"DD_LOADER_PACKAGE_PATH=" + iniScanDir,
			},
			libc: libraryrequirements.LibC("glibc:2.35"),
		},
		{
			name: "existing php scan dir",
			env: []string{
				"PHP_INI_SCAN_DIR=/some/path",
				"DD_LOADER_PACKAGE_PATH=/some/other/path",
			},
			out: []string{
				"PHP_INI_SCAN_DIR=/some/path:" + iniScanDir + "/linux-gnu/loader",
				"DD_LOADER_PACKAGE_PATH=" + iniScanDir,
			},
			libc: libraryrequirements.LibC("glibc:2.17"),
		},
		{
			name: "musl libc",
			env:  []string{},
			out: []string{
				"PHP_INI_SCAN_DIR=:" + iniScanDir + "/linux-musl/loader",
				"DD_LOADER_PACKAGE_PATH=" + iniScanDir,
			},
			libc: libraryrequirements.LibC("musl"),
		},
		{
			name: "old glibc",
			env:  []string{},
			out:  nil,
			libc: libraryrequirements.LibC("glibc:2.16"),
		},
		{
			name: "unknown libc",
			env:  []string{},
			out:  nil,
			libc: libraryrequirements.LibC("foo"),
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result, _ := php.LanguageSupport(ProcessInfo{Envs: d.env, Libc: d.libc})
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
				Arch:                 d.arch})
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
				Arch:                 d.arch})
			assert.Equal(t, d.res, res)
		})
	}
}

func TestInstallerInstallationLocation(t *testing.T) {
	tempDir := t.TempDir()
	err := os.MkdirAll(filepath.Join(tempDir, "datadog-apm-library-java", "0.0.1"), 0755)
	assert.NoError(t, err)
	err = os.WriteFile(filepath.Join(tempDir, "datadog-apm-library-java", "0.0.1", "dd-java-agent.jar"), []byte("test"), 0644)
	assert.NoError(t, err)
	err = os.MkdirAll(filepath.Join(tempDir, "datadog-apm-library-java", "0.0.2"), 0755)
	assert.NoError(t, err)
	err = os.WriteFile(filepath.Join(tempDir, "datadog-apm-library-java", "0.0.2", "dd-java-agent.jar"), []byte("test"), 0644)
	assert.NoError(t, err)

	// tmpdir may be symlinked
	resolvedTmpDir, err := filepath.EvalSymlinks(tempDir)
	assert.NoError(t, err)

	// Symlink to stable
	err = os.Symlink(filepath.Join(tempDir, "datadog-apm-library-java", "0.0.1"), filepath.Join(tempDir, "datadog-apm-library-java", "stable"))
	assert.NoError(t, err)
	installLocationStable, err := findUpdaterInstallationLocation(tempDir, "datadog-apm-library-java", "dd-java-agent.jar")
	assert.NoError(t, err)
	assert.Equal(t, filepath.Join(resolvedTmpDir, "datadog-apm-library-java", "0.0.1"), installLocationStable)

	// Symlink to experiment takes priority
	err = os.Symlink(filepath.Join(tempDir, "datadog-apm-library-java", "0.0.2"), filepath.Join(tempDir, "datadog-apm-library-java", "experiment"))
	assert.NoError(t, err)
	installLocationExperiment, err := findUpdaterInstallationLocation(tempDir, "datadog-apm-library-java", "dd-java-agent.jar")
	assert.NoError(t, err)
	assert.Equal(t, filepath.Join(resolvedTmpDir, "datadog-apm-library-java", "0.0.2"), installLocationExperiment)

	// Experiment symlinked to stable
	err = os.Remove(filepath.Join(tempDir, "datadog-apm-library-java", "experiment"))
	assert.NoError(t, err)
	err = os.Symlink(filepath.Join(tempDir, "datadog-apm-library-java", "stable"), filepath.Join(tempDir, "datadog-apm-library-java", "experiment"))
	assert.NoError(t, err)
	installLocationExperiment, err = findUpdaterInstallationLocation(tempDir, "datadog-apm-library-java", "dd-java-agent.jar")
	assert.NoError(t, err)
	assert.Equal(t, filepath.Join(resolvedTmpDir, "datadog-apm-library-java", "0.0.1"), installLocationExperiment)
}
