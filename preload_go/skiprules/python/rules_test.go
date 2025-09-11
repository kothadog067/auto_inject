//go:build linux

package python

import (
	"testing"
)

func TestCheckAnsible(t *testing.T) {
	testCases := []struct {
		name        string
		args        []string
		expectIgnore bool
		expectMatch string
	}{
		{
			name:        "Ansible playbook with AnsiballZ",
			args:        []string{"python", "/tmp/.ansible-tmp/ansible-tmp-123/AnsiballZ_setup.py"},
			expectIgnore: true,
			expectMatch: "/tmp/.ansible-tmp/ansible-tmp-123/AnsiballZ_setup.py",
		},
		{
			name:        "Another Ansible script",
			args:        []string{"python3", "/var/tmp/AnsiballZ_command.py"},
			expectIgnore: true,
			expectMatch: "/var/tmp/AnsiballZ_command.py",
		},
		{
			name:        "Regular Python script",
			args:        []string{"python", "/home/user/myapp.py"},
			expectIgnore: false,
			expectMatch: "",
		},
		{
			name:        "Python script without AnsiballZ",
			args:        []string{"python", "setup.py", "install"},
			expectIgnore: false,
			expectMatch: "",
		},
		{
			name:        "No Python file",
			args:        []string{"python", "-c", "print('hello')"},
			expectIgnore: false,
			expectMatch: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ignore, match := CheckAnsible(tc.args)
			if ignore != tc.expectIgnore {
				t.Errorf("CheckAnsible(%v) ignore = %v, expected %v", tc.args, ignore, tc.expectIgnore)
			}
			if match != tc.expectMatch {
				t.Errorf("CheckAnsible(%v) match = %q, expected %q", tc.args, match, tc.expectMatch)
			}
		})
	}
}

func TestGetMinVersion(t *testing.T) {
	expected := "3.7.0"
	result := GetMinVersion()
	if result != expected {
		t.Errorf("GetMinVersion() = %q, expected %q", result, expected)
	}
}