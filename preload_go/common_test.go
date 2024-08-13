package preload_go

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestResolveSocketsPath(t *testing.T) {
	expectedAPMDefault := filepath.Join(BinaryInstallPath, "/run/apm.socket")
	expectedDSDDefault := filepath.Join(BinaryInstallPath, "/run/dsd.socket")
	envFilePath = t.TempDir() + "/environment"

	// Test with no environment variable set
	apmPath, dsdPath := resolveSocketPaths()
	if apmPath != expectedAPMDefault {
		t.Errorf("Expected default APM path %s, got %s", expectedAPMDefault, apmPath)
	}
	if dsdPath != expectedDSDDefault {
		t.Errorf("Expected default DSD path %s, got %s", expectedDSDDefault, dsdPath)
	}

	// Test with wrong value in file
	err := os.WriteFile(envFilePath, []byte("DD_APM_RECEIVER_SOCKET=banana\nDD_DOGSTATSD_SOCKET=potato\n"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	apmPath, dsdPath = resolveSocketPaths()
	if apmPath != expectedAPMDefault {
		t.Errorf("Expected default APM path %s, got %s", expectedAPMDefault, apmPath)
	}
	if dsdPath != expectedDSDDefault {
		t.Errorf("Expected default DSD path %s, got %s", expectedDSDDefault, dsdPath)
	}

	// Test with environment variable set in env file
	err = os.WriteFile(envFilePath, []byte("DD_APM_RECEIVER_SOCKET=/tmp/test/apm.socket\nDD_DOGSTATSD_SOCKET=/tmp/test/dsd.socket"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	apmPath, dsdPath = resolveSocketPaths()
	if apmPath != "/tmp/test/apm.socket" {
		t.Errorf("Expected APM path /tmp/test/apm.socket, got %s", apmPath)
	}
	if dsdPath != "/tmp/test/dsd.socket" {
		t.Errorf("Expected DSD path /tmp/test/dsd.socket, got %s", dsdPath)
	}

	// Test with environment variable set in env var (APM only)
	os.Setenv("DD_APM_RECEIVER_SOCKET", "/tmp/test/env/apm.socket")
	apmPath, dsdPath = resolveSocketPaths()
	if apmPath != "/tmp/test/env/apm.socket" {
		t.Errorf("Expected APM path /tmp/test/env/apm.socket, got %s", apmPath)
	}
	if dsdPath != "/tmp/test/dsd.socket" {
		t.Errorf("Expected DSD path /tmp/test/dsd.socket, got %s", dsdPath)
	}

	// Test with environment variable set in env var (both)
	os.Setenv("DD_APM_RECEIVER_SOCKET", "/tmp/test/env/apm.socket")
	os.Setenv("DD_DOGSTATSD_SOCKET", "/tmp/test/env/dsd.socket")
	apmPath, dsdPath = resolveSocketPaths()
	if apmPath != "/tmp/test/env/apm.socket" {
		t.Errorf("Expected APM path /tmp/test/env/apm.socket, got %s", apmPath)
	}
	if dsdPath != "/tmp/test/env/dsd.socket" {
		t.Errorf("Expected DSD path /tmp/test/env/dsd.socket, got %s", dsdPath)
	}

	// Test with wrong env vars
	os.Remove(envFilePath)
	os.Setenv("DD_APM_RECEIVER_SOCKET", "banana")
	os.Setenv("DD_DOGSTATSD_SOCKET", "potato")
	apmPath, dsdPath = resolveSocketPaths()
	if apmPath != expectedAPMDefault {
		t.Errorf("Expected default APM path %s, got %s", expectedAPMDefault, apmPath)
	}
	if dsdPath != expectedDSDDefault {
		t.Errorf("Expected default DSD path %s, got %s", expectedDSDDefault, dsdPath)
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
