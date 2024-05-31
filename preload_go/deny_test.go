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
		result DenyOption
	}{
		{
			name:   "match_full_name",
			cmd:    "/usr/bin/ls",
			args:   []string{"ls", "-l"},
			result: DenyKeepPreload,
		},
		{
			name:   "match_cmd",
			cmd:    "/usr/local/bin/jps",
			args:   []string{"jps", "12345"},
			result: DenyStripPreload,
		},
		{
			name:   "match_nothing",
			cmd:    "/usr/local/bin/java",
			args:   []string{"java", "-jar", "Foo.jar"},
			result: Allow,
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
