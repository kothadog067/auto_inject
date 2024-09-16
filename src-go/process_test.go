package preload_go

import (
	"testing"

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
