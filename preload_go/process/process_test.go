package process_test

import (
	"strings"
	"testing"

	"github.com/datadog/preload_go/process"
)

func TestTruncateCommandLine(t *testing.T) {
	tests := []struct {
		name     string
		cmdline  string
		expected string
	}{
		{
			name:     "short command line",
			cmdline:  "python script.py --arg value",
			expected: "python script.py --arg value",
		},
		{
			name:     "exactly 255 characters",
			cmdline:  strings.Repeat("a", 255),
			expected: strings.Repeat("a", 255),
		},
		{
			name:     "256 characters (1 over limit)",
			cmdline:  strings.Repeat("b", 256),
			expected: strings.Repeat("b", 252) + "...",
		},
		{
			name:     "very long command line",
			cmdline:  strings.Repeat("x", 300), // Much longer than 255
			expected: strings.Repeat("x", 252) + "...",
		},
		{
			name:     "empty command line",
			cmdline:  "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := process.TruncateCommandLine(tt.cmdline)
			if len(result) > 255 {
				t.Errorf("TruncateCommandLine() result length %d exceeds 255 characters", len(result))
			}
			if result != tt.expected {
				t.Errorf("TruncateCommandLine() = %q, want %q", result, tt.expected)
			}
			// Verify that truncated strings end with "..."
			if len(tt.cmdline) > 255 && !strings.HasSuffix(result, "...") {
				t.Errorf("TruncateCommandLine() result should end with '...' for long input")
			}
		})
	}
}
