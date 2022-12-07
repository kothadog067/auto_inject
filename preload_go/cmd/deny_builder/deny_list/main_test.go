package main

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func Test_initDenyList(t *testing.T) {
	tests := []struct {
		name string
		path string
		want []string
	}{
		{
			name: "nominal case",
			path: "testdata/bin:testdata/sbin",
			want: []string{"testdata/bin/bin1", "testdata/bin/bin2", "testdata/sbin/sbin1"},
		},
		{
			name: "include empty path",
			path: "testdata/empty:testdata/bin:testdata/sbin",
			want: []string{"testdata/bin/bin1", "testdata/bin/bin2", "testdata/sbin/sbin1"},
		},
		{
			name: "include path not found",
			path: "testdata/notfound:testdata/bin:testdata/sbin",
			want: []string{"testdata/bin/bin1", "testdata/bin/bin2", "testdata/sbin/sbin1"},
		},
		{
			name: "path not found",
			path: "testdata/notfound",
			want: nil,
		},
		{
			name: "empty path",
			path: "testdata/empty",
			want: nil,
		},
		{
			name: "empty input",
			path: "",
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := initDenyList(tt.path)
			realWant := strings.Join(tt.want, "\n")
			if diff := cmp.Diff(got, realWant); diff != "" {
				t.Error(diff)
			}
		})
	}
}
