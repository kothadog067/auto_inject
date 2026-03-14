//go:build !windows

package preload_go

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDeny(t *testing.T) {
	data := []struct {
		name   string
		cmd    string
		args   []string
		result DenyInfo
	}{
		{
			name: "match_cmd",
			cmd:  "/usr/local/bin/semodule",
			args: []string{"semodule", "-l"},
			result: DenyInfo{
				Deny:          true,
				BlockChildren: false,
				Reason:        FilenameMatch,
				Match:         "semodule",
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
			result := Deny(true, d.cmd, d.args)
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
				assert.NoError(t, os.MkdirAll(filepath.Dir(d.file.path), 0o755))
				assert.NoError(t, os.WriteFile(d.file.path, []byte(d.file.content), 0o755))

			}
			result := Deny(true, d.cmd, d.args)
			assert.Equal(t, d.result, result)
		})
	}
}
