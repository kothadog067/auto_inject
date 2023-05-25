package main

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
)

func Test_writeFile(t *testing.T) {
	data := []struct {
		name        string
		guid        string
		outFilename string
		outArgs     []string
		outEnvp     []string
	}{
		{
			name:        "all_fields",
			guid:        genGuid(t),
			outFilename: "myfile1",
			outArgs:     []string{"a", "b", "c"},
			outEnvp:     []string{"x=y", "r=w"},
		},
		{
			name:        "all_fields_multi_line_arg",
			guid:        genGuid(t),
			outFilename: "myfile1",
			outArgs: []string{"a", "b", `multi

line`, "c"},
			outEnvp: []string{"x=y", "r=w"},
		},
		{
			name:        "no_args",
			guid:        genGuid(t),
			outFilename: "myfile1",
			outArgs:     []string{},
			outEnvp:     []string{"x=y", "r=w"},
		},
		{
			name:        "no_env",
			guid:        genGuid(t),
			outFilename: "myfile1",
			outArgs:     []string{"a", "b", "c"},
			outEnvp:     []string{},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			writeFile(d.guid, d.outFilename, d.outArgs, d.outEnvp)
			expected := buildExpected(d.outFilename, d.outArgs, d.outEnvp)
			actual, err := os.ReadFile("/tmp/dd_process_info_" + d.guid)
			if err != nil {
				t.Fatal("file not written", err)
			}
			if diff := cmp.Diff(expected, string(actual)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func buildExpected(outFilename string, outArgs []string, outEnvp []string) string {
	const sep = "\n\a\n"
	expected := strings.Join(
		[]string{
			outFilename,
			strconv.Itoa(len(outArgs)),
		}, sep)
	if len(outArgs) > 0 {
		expected = strings.Join([]string{expected, strings.Join(outArgs, sep)}, sep)
	}
	expected = strings.Join([]string{expected, strconv.Itoa(len(outEnvp))}, sep)
	if len(outEnvp) > 0 {
		expected = strings.Join([]string{expected, strings.Join(outEnvp, sep)}, sep)
	}
	expected = expected + sep
	return expected
}

func genGuid(t *testing.T) string {
	guid := uuid.NewString()
	t.Cleanup(func() {
		os.Remove("/tmp/dd_process_info_" + guid)
	})
	return guid
}
