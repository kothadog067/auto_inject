package preload_go

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/stretchr/testify/require"
)

func TestSockPath(t *testing.T) {
	tempDir := t.TempDir()

	APMSocketVarRun = filepath.Join(tempDir, "var_run_apm.socket")
	APMSocketDatadogAPM = filepath.Join(tempDir, "apm.socket")
	AgentConfigPath = filepath.Join(tempDir, "datadog.yaml")

	cleanupTestEnvironment := func() {
		os.Remove(APMSocketVarRun)
		os.Remove(APMSocketDatadogAPM)
		os.Remove(AgentConfigPath)
	}

	testCases := []struct {
		name               string
		fileSetup          func()
		expectedSocketPath string
	}{
		{
			name: "Socket exists in /var/run/datadog",
			fileSetup: func() {
				require.Nil(t, os.WriteFile(APMSocketVarRun, []byte(""), 0644))
			},
			expectedSocketPath: APMSocketVarRun,
		},
		{
			name: "Socket exists in /opt/datadog/apm",
			fileSetup: func() {
				require.Nil(t, os.WriteFile(APMSocketDatadogAPM, []byte(""), 0644))
			},
			expectedSocketPath: APMSocketDatadogAPM,
		},
		{
			name: "Socket path configured in datadog.yaml",
			fileSetup: func() {
				data := []byte("apm_config:\n  receiver_socket: " + tempDir + "custom_apm.socket")
				require.Nil(t, os.WriteFile(AgentConfigPath, data, 0644))
			},
			expectedSocketPath: tempDir + "custom_apm.socket",
		},
		{
			name:               "Default socket path used",
			fileSetup:          func() {},
			expectedSocketPath: BinaryInstallPath + "/run/apm.socket",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cleanupTestEnvironment()
			tc.fileSetup()

			result := resolveAPMSocketPath()
			if result != tc.expectedSocketPath {
				t.Errorf("Expected socket path %s, got %s", tc.expectedSocketPath, result)
			}
		})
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
