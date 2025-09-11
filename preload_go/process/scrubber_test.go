package process_test

import (
	"testing"

	"github.com/datadog/preload_go/process"
)

// There are more tests in the datadog-agent repository. This is a basic test to ensure the scrubber works as expected.
// https://github.com/DataDog/datadog-agent/blob/5ba5f1576b2619d695896e789194a9a7a82bd946/pkg/process/procutil/data_scrubber_test.go#L6
func TestScrubCommandLine(t *testing.T) {
	tests := []struct {
		name     string
		cmdline  string
		expected string
	}{
		{
			name:     "no sensitive words",
			cmdline:  "python script.py --arg value",
			expected: "python script.py --arg value",
		},
		{
			name:     "with sensitive words",
			cmdline:  "python script.py --password secret --auth_token abc123",
			expected: "python script.py --password ******** --auth_token ********",
		},
		{
			name:     "with special characters",
			cmdline:  "python script.py --password=secret!@# --auth_token=abc123",
			expected: "python script.py --password=******** --auth_token=********",
		},
		{
			name:     "with multiple occurrences",
			cmdline:  "python script.py --password secret --password another_secret",
			expected: "python script.py --password ******** --password ********",
		},
		{
			name:     "with mixed case",
			cmdline:  "python script.py --Password secret --Auth_Token abc123",
			expected: "python script.py --Password ******** --Auth_Token ********",
		},
		{
			name:     "java system property with key",
			cmdline:  "java -Dzepher.key=exampleKey123",
			expected: "java -Dzepher.key=********",
		},
		{
			name:     "java system property with token",
			cmdline:  "java -Dauth.token=abc123",
			expected: "java -Dauth.token=********",
		},
		{
			name:     "java system property with secret",
			cmdline:  "java -Dapp.secret.key=value",
			expected: "java -Dapp.secret.key=********",
		},
		{
			name:     "java system property with password",
			cmdline:  "java -Dspring.datasource.password=dbpass",
			expected: "java -Dspring.datasource.password=********",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := process.ScrubCommandLine(tt.cmdline)
			if result != tt.expected {
				t.Errorf("ScrubCommandLine() = %v, want %v", result, tt.expected)
			}
		})
	}
}
