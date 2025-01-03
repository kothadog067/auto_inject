package preload_go

import (
	"testing"

	"github.com/datadog/preload_go/langprocessor"
	"github.com/stretchr/testify/assert"

	"go.uber.org/zap"
)

func TestLanguageNamesAreValid(t *testing.T) {

	names := map[string]struct{}{}
	for _, i := range langprocessor.AllLangProcessors {
		name := i.Name()
		_, ok := supportedLangNames[name]
		assert.True(t, ok, "%v langProcessor must should have a valid name", i)
		names[name] = struct{}{}
	}

	for _, output := range supportedLangNames {
		_, ok := names[output]
		assert.True(t, ok, "%s must be a LangProcessor.Name()", output)
	}
}

func TestAgentLanguagesDetected(t *testing.T) {
	type mockEnvVar struct {
		found bool
		value string
	}

	testData := []struct {
		name     string
		langs    mockEnvVar
		injected mockEnvVar
		expected *AgentLanguagesDetected
	}{
		{
			name: "no vars returns nil",
		},
		{
			name:  "incompatible visibility returns nil",
			langs: mockEnvVar{true, "php"},
		},
		{
			name:     "incompatible visibility returns nil",
			injected: mockEnvVar{true, "true"},
		},
		{
			name:     "one lang works",
			langs:    mockEnvVar{true, "php"},
			injected: mockEnvVar{true, "false"},
			expected: &AgentLanguagesDetected{
				Languages: []string{"php"},
				Injected:  false,
			},
		},
		{
			name:     "empty returns unknown",
			langs:    mockEnvVar{true, ""},
			injected: mockEnvVar{true, "false"},
			expected: &AgentLanguagesDetected{
				Languages: []string{"unknown"},
			},
		},
		{
			name:     "invalid lang returns nil",
			langs:    mockEnvVar{true, "foo"},
			injected: mockEnvVar{true, "false"},
		},
		{
			name:     "repeated lang returns nil",
			langs:    mockEnvVar{true, "php,php"},
			injected: mockEnvVar{true, "false"},
		},
		{
			name:     "repeated lang returns nil",
			langs:    mockEnvVar{true, "php,php"},
			injected: mockEnvVar{true, "false"},
		},
		{
			name:     "node is valid",
			langs:    mockEnvVar{true, "nodejs,php"},
			injected: mockEnvVar{true, "false"},
			expected: &AgentLanguagesDetected{
				Languages: []string{"nodejs", "php"},
			},
		},
		{
			name:     "js is valid as an alias for node",
			langs:    mockEnvVar{true, "js,php"},
			injected: mockEnvVar{true, "false"},
			expected: &AgentLanguagesDetected{
				Languages: []string{"nodejs", "php"},
			},
		},
		{
			name:     "node 2x is not valid",
			langs:    mockEnvVar{true, "js,nodejs"},
			injected: mockEnvVar{true, "false"},
		},
		{
			name:     "we cant have more langs than langs",
			langs:    mockEnvVar{true, "js,php,dotnet,ruby,nodejs"}, // this code path is likely impossible
			injected: mockEnvVar{true, "false"},
		},
		{
			name:     "valid and enabled",
			langs:    mockEnvVar{true, "js,php,dotnet"},
			injected: mockEnvVar{true, "true"},
			expected: &AgentLanguagesDetected{
				Languages: []string{"nodejs", "php", "dotnet"},
				Injected:  true,
			},
		},
		{
			name:     "missing injected var ingored",
			langs:    mockEnvVar{true, "js,php,dotnet"},
			injected: mockEnvVar{true, ""},
			expected: nil,
		},
		{
			name:     "invalid injected var ingored",
			langs:    mockEnvVar{true, "js,php,dotnet"},
			injected: mockEnvVar{true, "asdfasdf"},
			expected: nil,
		},
	}

	for _, tt := range testData {
		t.Run(tt.name, func(t *testing.T) {
			var envLookup envLookupFunc = func(name string) (string, bool) {
				if name == envKeyLanguagesDetected {
					return tt.langs.value, tt.langs.found
				} else if name == envKeyLanguageDetectionInjectionEnabled {
					return tt.injected.value, tt.injected.found
				}
				return "", false
			}

			detected := getAgentLanguagesDetected(envLookup, zap.NewNop())
			assert.Equal(t, tt.expected, detected)
		})
	}

}
