package preload_go

import (
	"testing"

	"github.com/google/go-cmp/cmp"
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
				Reason:        FullPathmatch,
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
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			result := Deny(d.cmd, d.args)
			if diff := cmp.Diff(result, d.result); diff != "" {
				t.Error(diff)
			}
		})
	}
}
