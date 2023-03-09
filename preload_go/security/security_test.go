package security

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestFilterEnvs(t *testing.T) {
	data := []struct {
		name string
		in   []string
		out  []string
	}{
		{
			name: "empty",
			in:   nil,
			out:  nil,
		},
		{
			name: "empty2",
			in:   []string{},
			out:  []string{},
		},
		{
			name: "none",
			in:   []string{"A=B", "C=D", "E=F"},
			out:  []string{},
		},
		{
			name: "all",
			in:   []string{"DD_A=B", "DD_C=D", "DD_E=F"},
			out:  []string{"DD_A=B", "DD_C=D", "DD_E=F"},
		},
		{
			name: "some",
			in:   []string{"DD_A=B", "DD_C=D", "A=B", "C=D", "E=F", "DD_E=F"},
			out:  []string{"DD_A=B", "DD_C=D", "DD_E=F"},
		},
		{
			name: "no_DD_API_KEY",
			in:   []string{"DD_A=B", "DD_API_KEY=asdf", "DD_C=D", "A=B", "C=D", "E=F", "DD_E=F"},
			out:  []string{"DD_A=B", "DD_C=D", "DD_E=F"},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			out := FilterEnvs(d.in)
			if diff := cmp.Diff(out, d.out); diff != "" {
				t.Error(diff)
			}
		})
	}
}
