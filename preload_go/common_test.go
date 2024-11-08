package preload_go

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func Test_mergeEnvs(t *testing.T) {
	tests := []struct {
		name     string
		inputOld map[string]string
		inputNew map[string]string
		expected map[string]string
	}{
		{
			name:     "intersection",
			inputOld: map[string]string{"k1": "v1.old", "k2": "v2.old"},
			inputNew: map[string]string{"k2": "v2.new", "k3": "v3.new"},
			expected: map[string]string{"k1": "v1.old", "k2": "v2.new", "k3": "v3.new"},
		},
		{
			name:     "no intersection",
			inputOld: map[string]string{"k1": "v1.old", "k2": "v2.old"},
			inputNew: map[string]string{"k3": "v3.new", "k4": "v4.new"},
			expected: map[string]string{"k1": "v1.old", "k2": "v2.old", "k3": "v3.new", "k4": "v4.new"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actualEnvs := mergeEnvs(tt.inputOld, tt.inputNew)
			if diff := cmp.Diff(actualEnvs, tt.expected); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_envMapToSlice(t *testing.T) {
	tests := []struct {
		name      string
		inputEnvs map[string]string
		expected  []string
	}{
		{
			name:      "nominal case",
			inputEnvs: map[string]string{"k1": "v1", "k2": "v2"},
			expected:  []string{"k1=v1", "k2=v2"},
		},
		{
			name:      "empty input",
			inputEnvs: map[string]string{},
			expected:  []string{},
		},
		{
			name:      "empty val",
			inputEnvs: map[string]string{"k1": ""},
			expected:  []string{"k1="},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actualEnvs := envMapToSlice(tt.inputEnvs)
			less := func(a, b string) bool { return a < b }
			if diff := cmp.Diff(actualEnvs, tt.expected, cmpopts.SortSlices(less)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func Test_envSliceToMap(t *testing.T) {
	tests := []struct {
		name      string
		inputEnvs []string
		expected  map[string]string
	}{
		{
			name:      "nominal case",
			inputEnvs: []string{"k1=v1", "k2=v2"},
			expected:  map[string]string{"k1": "v1", "k2": "v2"},
		},
		{
			name:      "empty input",
			inputEnvs: []string{},
			expected:  map[string]string{},
		},
		{
			name:      "invalid env",
			inputEnvs: []string{"k1"},
			expected:  map[string]string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actualEnvs := envSliceToMap(tt.inputEnvs)
			if diff := cmp.Diff(actualEnvs, tt.expected); diff != "" {
				t.Error(diff)
			}
		})
	}
}
