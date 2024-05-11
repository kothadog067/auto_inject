package preload_go

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestResolveAPMSocketPath(t *testing.T) {
	expectedDefault := filepath.Join(BinaryInstallPath, "/run/apm.socket")
	testPath := "/tmp/test/apm.socket"
	testPathEnv := "/tmp/test/env/apm.socket"

	// Test with no environment variable set
	if path := resolveAPMSocketPath(); path != expectedDefault {
		t.Errorf("Expected default path %s, got %s", expectedDefault, path)
	}

	// Test with environment variable set in env file
	envFilePath = t.TempDir() + "/environment"
	os.WriteFile(envFilePath, []byte("DD_APM_RECEIVER_SOCKET="+testPath), 0644)
	if path := resolveAPMSocketPath(); path != testPath {
		t.Errorf("Expected environment path %s, got %s", testPath, path)
	}

	// Test with environment variable set in env var
	os.Setenv("DD_APM_RECEIVER_SOCKET", testPathEnv)
	if path := resolveAPMSocketPath(); path != testPathEnv {
		t.Errorf("Expected environment path %s, got %s", testPathEnv, path)
	}
}

func TestResolvedDogstatsdPath(t *testing.T) {
	expectedDefault := filepath.Join(BinaryInstallPath, "/run/dsd.socket")
	testPath := "/tmp/test/dsd.socket"
	testPathEnv := "/tmp/test/env/dsd.socket"

	// Test with no environment variable set
	if path := resolvedDogstatsdPath(); path != expectedDefault {
		t.Errorf("Expected default path %s, got %s", expectedDefault, path)
	}

	// Test with environment variable set in env file
	envFilePath = t.TempDir() + "/environment"
	os.WriteFile(envFilePath, []byte("DD_DOGSTATSD_SOCKET="+testPath), 0644)
	if path := resolvedDogstatsdPath(); path != testPath {
		t.Errorf("Expected environment path %s, got %s", testPath, path)
	}

	// Test with environment variable set in env var
	os.Setenv("DD_DOGSTATSD_SOCKET", testPathEnv)
	if path := resolvedDogstatsdPath(); path != testPathEnv {
		t.Errorf("Expected environment path %s, got %s", testPath, path)
	}
}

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
