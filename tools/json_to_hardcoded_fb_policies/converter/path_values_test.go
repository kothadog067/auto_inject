package converter

import (
	"testing"

	wls "github.com/DataDog/dd-policy-engine/go/schema/dd/wls"

	flatbuffers "github.com/google/flatbuffers/go"
)

func TestJsonStrValueTypeToWls(t *testing.T) {
	tests := []struct {
		name        string
		valueType   string
		expected    wls.StringEvaluators
		expectError bool
		description string
	}{
		{
			name:        "exe_full_path",
			valueType:   "exe_full_path",
			expected:    wls.StringEvaluatorsPROCESS_EXE_FULL_PATH,
			expectError: false,
			description: "Full path of the executable",
		},
		{
			name:        "class",
			valueType:   "class",
			expected:    wls.StringEvaluatorsRUNTIME_ENTRY_POINT_CLASS,
			expectError: false,
			description: "Runtime entry point class",
		},
		{
			name:        "entry_file",
			valueType:   "entry_file",
			expected:    wls.StringEvaluatorsRUNTIME_ENTRY_POINT_FILE,
			expectError: false,
			description: "Runtime entry point file",
		},
		{
			name:        "unknown_type",
			valueType:   "unknown",
			expected:    wls.StringEvaluatorsSTRING_EVAL_UNKNOWN,
			expectError: true,
			description: "Unknown value type should return error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := JsonStrValueTypeToWls(tt.valueType)

			if tt.expectError && err == nil {
				t.Errorf("Expected error for JsonStrValueTypeToWls(%s) but got none", tt.valueType)
			}

			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error for JsonStrValueTypeToWls(%s): %v", tt.valueType, err)
			}

			if result != tt.expected {
				t.Errorf("JsonStrValueTypeToWls(%s) = %v, want %v", tt.valueType, result, tt.expected)
			}
		})
	}
}

func TestJsonStrCompareStrategyToWls(t *testing.T) {
	tests := []struct {
		name        string
		cmpStrategy string
		expected    wls.CmpTypeSTR
		expectError bool
	}{
		{"prefix", "prefix", wls.CmpTypeSTRCMP_PREFIX, false},
		{"suffix", "suffix", wls.CmpTypeSTRCMP_SUFFIX, false},
		{"contains", "contains", wls.CmpTypeSTRCMP_CONTAINS, false},
		{"equals", "equals", wls.CmpTypeSTRCMP_EXACT, false},
		{"unknown", "unknown", wls.CmpTypeSTRCMP_STR_UNKNOWN, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := JsonStrCompareStrategyToWls(tt.cmpStrategy)

			if tt.expectError && err == nil {
				t.Errorf("Expected error for JsonStrCompareStrategyToWls(%s) but got none", tt.cmpStrategy)
			}

			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error for JsonStrCompareStrategyToWls(%s): %v", tt.cmpStrategy, err)
			}

			if result != tt.expected {
				t.Errorf("JsonStrCompareStrategyToWls(%s) = %v, want %v", tt.cmpStrategy, result, tt.expected)
			}
		})
	}
}

func TestJSONPathValueConvertToWLS(t *testing.T) {
	tests := []struct {
		name        string
		pathValue   JSONPathValue
		expectError bool
	}{
		{
			name: "Basic conversion",
			pathValue: JSONPathValue{
				Cmp_strategy: "prefix",
				Value:        "test_value",
				Value_type:   "exe_full_path",
			},
			expectError: false,
		},
		{
			name: "Different strategy",
			pathValue: JSONPathValue{
				Cmp_strategy: "suffix",
				Value:        "test_value",
				Value_type:   "class",
			},
			expectError: false,
		},
		{
			name: "Invalid value type",
			pathValue: JSONPathValue{
				Cmp_strategy: "equals",
				Value:        "test_value",
				Value_type:   "unknown_type",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := flatbuffers.NewBuilder(0)
			offset, err := tt.pathValue.ConvertToWLS(builder)

			if tt.expectError && err == nil {
				t.Errorf("Expected error but got none")
			}

			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if offset == 0 && !tt.expectError {
				t.Errorf("Expected valid offset but got 0")
			}

			// Cannot test exact result content since flatbuffers serialization is complex
			// and we'd need to deserialize to check, but at least we verify it produces something
		})
	}
}
