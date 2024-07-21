// Check User defined ignored processes patterns
package preload_go

import (
	"testing"
)

type addTest struct {
	checkProcess     string
	ignoredProcesses []string
	shouldSkip       string
}

var addTests = []addTest{
	addTest{"myCustomProcess", []string{"myCustomProcess2", "myCustomProcess"}, ""},
	addTest{"myCustomProcess", []string{"myCustomProcess2", "**/myCustomProcess"}, ""},
	addTest{"/home/user/anyProcess", []string{"myCustomProcess2", "/home/user/*"}, ""},
	addTest{"/home/user/myProcess", []string{"myCustomProcess2", "/home/*/*"}, ""},
	addTest{"/home/user/myProcess", []string{"myCustomProcess2", "/home/*/myProcess"}, ""},
	addTest{"/home/user/myCustomProcess", []string{"myCustomProcess2", "**/myCustomProcess"}, ""},
	addTest{"/home/user/myCustomProcess3", []string{"myCustomProcess2", "**/myCustomProcess"}, ""},
	addTest{"/home/user/other/myCustomProcess", []string{"myCustomProcess2", "/home/**/myCustomProcess"}, ""},
	addTest{"/homeX/user/other/myCustomProcess", []string{"myCustomProcess2", "/home/**/myCustomProcess"}, ""},
	addTest{"/home/user/other/myCustomProcess", []string{"/home/user/other/myCustomProcess", "test"}, ""},
	//If the list is empty, we should not skip the process
	addTest{"/home/user/other/myCustomProcess", []string{"", "test"}, ""},
	addTest{"/home/user/other/myCustomProcess", nil, ""},
	//If there is an error on the pattern, we should not skip the process
	addTest{"myCustomProcess", []string{"other", "/\\\\\\\\\\\\\\\\\\"}, ""},
}

func TestUserIgnoredProcesses(t *testing.T) {

	for _, test := range addTests {
		if output, _ := isUserIgnoredProcess(test.checkProcess, test.ignoredProcesses); output != test.shouldSkip {
			t.Errorf("isUserIgnoredProcess:Process  %q should skipped [%s] but the results was [%s]", test.checkProcess, test.shouldSkip, output)
		}
	}

}
