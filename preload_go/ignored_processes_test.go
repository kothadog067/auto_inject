// Check User defined ignored processes patterns
package preload_go

import (
	"testing"

	"go.uber.org/zap"
)

type addTest struct {
	checkProcess     string
	ignoredProcesses []string
	shouldSkip       bool
}

var addTests = []addTest{
	addTest{"myCustomProcess", []string{"myCustomProcess2", "myCustomProcess"}, true},
	addTest{"myCustomProcess", []string{"myCustomProcess2", "**/myCustomProcess"}, true},
	addTest{"/home/user/anyProcess", []string{"myCustomProcess2", "/home/user/*"}, true},
	addTest{"/home/user/myProcess", []string{"myCustomProcess2", "/home/*/*"}, true},
	addTest{"/home/user/myProcess", []string{"myCustomProcess2", "/home/*/myProcess"}, true},
	addTest{"/home/user/myCustomProcess", []string{"myCustomProcess2", "**/myCustomProcess"}, true},
	addTest{"/home/user/myCustomProcess3", []string{"myCustomProcess2", "**/myCustomProcess"}, false},
	addTest{"/home/user/other/myCustomProcess", []string{"myCustomProcess2", "/home/**/myCustomProcess"}, true},
	addTest{"/homeX/user/other/myCustomProcess", []string{"myCustomProcess2", "/home/**/myCustomProcess"}, false},
	addTest{"/home/user/other/myCustomProcess", []string{"/home/user/other/myCustomProcess", "test"}, true},
	//If the list is empty, we should not skip the process
	addTest{"/home/user/other/myCustomProcess", []string{"", "test"}, false},
	addTest{"/home/user/other/myCustomProcess", nil, false},
	//If there is an error on the pattern, we should not skip the process
	addTest{"myCustomProcess", []string{"other", "/\\\\\\\\\\\\\\\\\\"}, false},
}

func TestUserIgnoredProcesses(t *testing.T) {

	for _, test := range addTests {
		if output := UserIgnoredProcesses(zap.NewNop(), test.checkProcess, test.ignoredProcesses); output != test.shouldSkip {
			t.Errorf("UserIgnoredProcesses:Process  %q should skipped [%t] but the results was [%t]", test.checkProcess, test.shouldSkip, output)
		}
	}

}
