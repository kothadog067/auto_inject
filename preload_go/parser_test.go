package main

import (
	"errors"
	"github.com/google/go-cmp/cmp"
	"testing"
)

func TestFindName(t *testing.T) {
	// stub test, doesn't do anything yet
	n, err := FindName(ProcessInfo{})
	if n != "" {
		t.Error("expected no name, got ", n)
	}
	if err != nil {
		t.Error("expected no error, got ", err)
	}
}

type TestConfigReader struct {
	getConfig func(name string, pi ProcessInfo) (ProcessInfoResult, error)
}

func (tcr TestConfigReader) GetConfig(name string, pi ProcessInfo) (ProcessInfoResult, error) {
	return tcr.getConfig(name, pi)
}

func TestProcessor_Parser(t *testing.T) {
	p := Processor{ConfigReader: TestConfigReader{}}
	data := []struct {
		testName string
		f        func(name string, pi ProcessInfo) (ProcessInfoResult, error)
		name     string
		pi       ProcessInfo
		pir      ProcessInfoResult
		errMsg   string
	}{
		{
			testName: "golden_path",
			f: func(name string, pi ProcessInfo) (ProcessInfoResult, error) {
				return ProcessInfoResult{
					ProcessInfo: pi,
					Found:       true,
				}, nil
			},
			name:   "tfunc",
			pi:     ProcessInfo{"tfunc", []string{"a", "b"}, []string{"x=y"}},
			pir:    ProcessInfoResult{ProcessInfo: ProcessInfo{"tfunc", []string{"a", "b"}, []string{"x=y"}}, Found: true},
			errMsg: "",
		},
		{
			testName: "error",
			f: func(name string, pi ProcessInfo) (ProcessInfoResult, error) {
				return ProcessInfoResult{}, errors.New("error")
			},
			name:   "tfunc",
			pi:     ProcessInfo{"tfunc", []string{"a", "b"}, []string{"x=y"}},
			pir:    ProcessInfoResult{},
			errMsg: "error",
		},
	}
	for _, d := range data {
		t.Run(d.testName, func(t *testing.T) {
			p.ConfigReader = TestConfigReader{d.f}
			result, err := p.Parser(d.pi)
			var errMsg string
			if err != nil {
				errMsg = err.Error()
			}
			if diff := cmp.Diff(result, d.pir); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(errMsg, d.errMsg); diff != "" {
				t.Error(diff)
			}
		})
	}
}
