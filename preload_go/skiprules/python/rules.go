//go:build linux

package python

import (
	"strings"
)

const pythonMinVersion = "3.7.0"

// CheckAnsible checks if Python process is an Ansible playbook
func CheckAnsible(args []string) (bool, string) {
	for _, arg := range args {
		if strings.HasSuffix(arg, ".py") {
			if strings.Contains(arg, "AnsiballZ") {
				return true, arg
			}
		}
	}
	return false, ""
}

// GetMinVersion returns the minimum supported Python version
func GetMinVersion() string {
	return pythonMinVersion
}