package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestFilterUnique(t *testing.T) {
	testData := []struct {
		in, out []string
		f       func(string) bool
	}{
		{
			in:  nil,
			out: nil,
		},
		{
			in:  []string{"foo", "bar"},
			out: []string{"foo", "bar"},
		},
		{
			in:  []string{"foo", "bar", "foo"},
			out: []string{"foo", "bar"},
		},
		{
			in:  []string{"foo", "bar", "foo"},
			out: []string{"foo"},
			f:   func(in string) bool { return in != "bar" },
		},
	}

	for idx, tt := range testData {
		t.Run(fmt.Sprintf("n-%d", idx), func(t *testing.T) {
			actual := filterUnique(tt.in, tt.f)
			if !reflect.DeepEqual(tt.out, actual) {
				t.Error("expected two equal arrays", tt.out, actual)
			}
		})
	}

}
