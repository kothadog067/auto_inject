// Check User defined ignored processes patterns
package preload_go

import (
	"testing"
)

func TestUserIgnoredProcesses(t *testing.T) {
	var data = []struct {
		checkProcess     string
		ignoredProcesses []string
		shouldSkip       string
	}{
		{"myCustomProcess", []string{"myCustomProcess2", "myCustomProcess"}, "myCustomProcess"},
		{"myCustomProcess", []string{"myCustomProcess2", "**/myCustomProcess"}, "**/myCustomProcess"},
		{"/home/user/anyProcess", []string{"myCustomProcess2", "/home/user/*"}, "/home/user/*"},
		{"/home/user/myProcess", []string{"myCustomProcess2", "/home/*/*"}, "/home/*/*"},
		{"/home/user/myProcess", []string{"myCustomProcess2", "/home/*/myProcess"}, "/home/*/myProcess"},
		{"/home/user/myCustomProcess", []string{"myCustomProcess2", "**/myCustomProcess"}, "**/myCustomProcess"},
		{"/home/user/myCustomProcess3", []string{"myCustomProcess2", "**/myCustomProcess"}, ""},
		{"/home/user/other/myCustomProcess", []string{"myCustomProcess2", "/home/**/myCustomProcess"}, "/home/**/myCustomProcess"},
		{"/homeX/user/other/myCustomProcess", []string{"myCustomProcess2", "/home/**/myCustomProcess"}, ""},
		{"/home/user/other/myCustomProcess", []string{"/home/user/other/myCustomProcess", "test"}, "/home/user/other/myCustomProcess"},
		//If the list is empty, we should not skip the process
		{"/home/user/other/myCustomProcess", []string{"", "test"}, ""},
		{"/home/user/other/myCustomProcess", nil, ""},
		//If there is an error on the pattern, we should not skip the process
		{"myCustomProcess", []string{"other", "/\\\\\\\\\\\\\\\\\\"}, ""},
	}
	for _, test := range data {
		t.Run(test.checkProcess, func(t *testing.T) {
			if output, _ := isUserIgnoredProcess(test.checkProcess, test.ignoredProcesses); output != test.shouldSkip {
				t.Errorf("isUserIgnoredProcess:Process  %q should be skipped [%s] but the results was [%s]", test.checkProcess, test.shouldSkip, output)
			}
		})
	}

}
