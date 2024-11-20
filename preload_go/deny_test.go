package preload_go

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestDeny(t *testing.T) {
	data := []struct {
		name   string
		cmd    string
		args   []string
		result DenyInfo
	}{
		{
			name: "match_full_name",
			cmd:  "/usr/bin/ls",
			args: []string{"ls", "-l"},
			result: DenyInfo{
				Deny:          true,
				BlockChildren: false,
				Reason:        SystemDirMatch,
				Match:         "/usr/bin/ls",
			},
		},
		{
			name: "match_cmd",
			cmd:  "/usr/local/bin/jps",
			args: []string{"jps", "12345"},
			result: DenyInfo{
				Deny:          true,
				BlockChildren: false,
				Reason:        FilenameMatch,
				Match:         "jps",
			},
		},
		{
			name: "match_nothing",
			cmd:  "/usr/local/bin/java",
			args: []string{"java", "-jar", "Foo.jar"},
			result: DenyInfo{
				Deny: false,
			},
		},
		{
			name: "match_shell_script",
			cmd:  "/bin/bash",
			args: []string{"/bin/bash", "-x", "-o", "pipefail", "~/bin/kafka-cluster.sh", "get"},
			result: DenyInfo{
				Deny:          true,
				BlockChildren: true,
				Reason:        ShellScriptMatch,
				Match:         "kafka-cluster.sh",
			},
		},
		{
			name: "match_denied_dir",
			cmd:  "/opt/datadog-agent/bin/agent/agent",
			args: []string{"/opt/datadog-agent/bin/agent/agent", "status"},
			result: DenyInfo{
				Deny:          true,
				BlockChildren: true,
				Reason:        DeniedDirMatch,
				Match:         "/opt/datadog-agent",
			},
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := Deny(CommandLineEvaluator{}, d.cmd, d.args)
			assert.Equal(t, d.result, result)
		})
	}
}

func TestDenyPython(t *testing.T) {
	deniedPythonVersions := []string{"2", "2.7", "3.0", "3.1", "3.2", "3.3", "3.4", "3.5", "3.6"}
	allowedPythonVersions := []string{"3", "3.7", "3.8", "3.9", "3.10", "3.11", "3.12", "3.13", "3.14", "3.15"}

	data := []struct {
		name   string
		cmd    string
		args   []string
		result DenyInfo
	}{}

	for _, version := range deniedPythonVersions {
		data = append(data, struct {
			name   string
			cmd    string
			args   []string
			result DenyInfo
		}{
			name: "deny_python_" + version,
			cmd:  "/usr/bin/python" + version,
			args: []string{"python" + version, "-c", "print('Hello, World!')"},
			result: DenyInfo{
				Deny:          true,
				BlockChildren: false,
				Reason:        FilenameMatch,
				Match:         "python" + version,
			},
		})
	}

	for _, version := range allowedPythonVersions {
		data = append(data, struct {
			name   string
			cmd    string
			args   []string
			result DenyInfo
		}{
			name: "allow_python_" + version,
			cmd:  "/usr/bin/python" + version,
			args: []string{"python" + version, "-c", "print('Hello, World!')"},
			result: DenyInfo{
				Deny: false,
			},
		})
	}

	logger := zap.NewNop()
	debRpmTmpDir := t.TempDir()
	ic := InjectConfig{
		IgnoredArguments:   IgnoredArguments{},
		Platform:           PlatformDocker,
		ImmediateTelemetry: true,
		DebRpmPackagePath:  debRpmTmpDir,
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := Deny(NewCommandLineEvaluator(logger, ic), d.cmd, d.args)
			assert.Equal(t, d.result, result)
		})
	}
}

func TestDenyShebang(t *testing.T) {
	testSystemDir := t.TempDir()
	absSystemDir := testSystemDir
	if runtime.GOOS == "darwin" {
		absSystemDir = filepath.Join("/private", testSystemDir)
	}
	systemDirectories[absSystemDir] = struct{}{}
	type file struct {
		path    string
		content string
	}

	data := []struct {
		name   string
		cmd    string
		file   file
		args   []string
		result DenyInfo
	}{
		{
			name: "simple_shebang",
			cmd:  "/usr/bin/python",
			args: []string{"/usr/bin/python", filepath.Join(testSystemDir, "pydoc")},
			file: file{
				content: "#!/usr/bin/python",
				path:    filepath.Join(testSystemDir, "pydoc"),
			},
			result: DenyInfo{
				Deny:          true,
				BlockChildren: false,
				Reason:        SheBangSystemDirMatch,
				Match:         filepath.Join(absSystemDir, "pydoc"),
			},
		},
		{
			name: "env_shebang",
			cmd:  "/usr/bin/node",
			args: []string{"node", filepath.Join(testSystemDir, "babeljs-node")},
			file: file{
				content: "#!/usr/bin/env node",
				path:    filepath.Join(testSystemDir, "babeljs-node"),
			},
			result: DenyInfo{
				Deny:          true,
				BlockChildren: false,
				Reason:        SheBangSystemDirMatch,
				Match:         filepath.Join(absSystemDir, "babeljs-node"),
			},
		},
		{
			name: "interpreter_args",
			cmd:  "/usr/bin/node",
			args: []string{"node", "--no-deprecation", "--expose-gc", filepath.Join(testSystemDir, "babeljs-node")},
			file: file{
				content: "#!/usr/bin/env node",
				path:    filepath.Join(testSystemDir, "babeljs-node"),
			},
			result: DenyInfo{
				Deny:          true,
				BlockChildren: false,
				Reason:        SheBangSystemDirMatch,
				Match:         filepath.Join(absSystemDir, "babeljs-node"),
			},
		},
		{
			name: "extra_args",
			cmd:  "/usr/bin/node",
			args: []string{"node", filepath.Join(testSystemDir, "babeljs-node"), "aaaaaaaaaaaaaaa"},
			file: file{
				content: "#!/usr/bin/env node",
				path:    filepath.Join(testSystemDir, "babeljs-node"),
			},
			result: DenyInfo{
				Deny:          true,
				BlockChildren: false,
				Reason:        SheBangSystemDirMatch,
				Match:         filepath.Join(absSystemDir, "babeljs-node"),
			},
		},
		{
			name: "unknown_arg",
			cmd:  "/usr/bin/node",
			args: []string{"node", "unknown-arg", filepath.Join(testSystemDir, "babeljs-node")},
			file: file{
				content: "#!/usr/bin/env node",
				path:    filepath.Join(testSystemDir, "babeljs-node"),
			},
			result: DenyInfo{
				Deny: false,
			},
		},
		{
			name: "other_dir",
			cmd:  "/usr/bin/node",
			args: []string{"node", filepath.Join(testSystemDir, "other_dir", "not_shebang")},
			file: file{
				content: "#!/usr/bin/env node",
				path:    filepath.Join(testSystemDir, "other_dir", "babeljs-node"),
			},
			result: DenyInfo{
				Deny: false,
			},
		},
		{
			name: "not_shebang",
			cmd:  "/usr/bin/node",
			args: []string{"node", filepath.Join(testSystemDir, "not_shebang")},
			file: file{
				content: "aaaa",
				path:    filepath.Join(testSystemDir, "babeljs-node"),
			},
			result: DenyInfo{
				Deny: false,
			},
		},
		{
			name: "no_file",
			cmd:  "/usr/bin/node",
			args: []string{"node", filepath.Join(testSystemDir, "no-file")},
			result: DenyInfo{
				Deny: false,
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			if d.file.path != "" {
				assert.NoError(t, os.MkdirAll(filepath.Dir(d.file.path), 0755))
				assert.NoError(t, os.WriteFile(d.file.path, []byte(d.file.content), 0755))

			}
			result := Deny(NewCommandLineEvaluator(nil, InjectConfig{}), d.cmd, d.args)
			assert.Equal(t, d.result, result)
		})
	}
}
