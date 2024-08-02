package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/datadog/preload_go"
	"github.com/datadog/preload_go/telemetry"
	"go.uber.org/zap"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/google/go-cmp/cmp"
)

type logLine struct {
	Level string `json:"level"`
	Msg   string `json:"msg"`
}

func parseJsonStderr(stderr []byte) ([]logLine, error) {
	var logs []logLine
	splitErr := bytes.Split(stderr, []byte("\n"))
	// -1 as there's a newline at the end
	for _, l := range splitErr[:len(splitErr)-1] {
		var log logLine
		err := json.Unmarshal(l, &log)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}

func Test_CLI(t *testing.T) {
	tmpDir := t.TempDir()
	binaryPath := filepath.Join(tmpDir, "main")
	cmd := exec.Command("go", "build", "-o", binaryPath, "main.go")
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to build main.go: %v", err)
	}

	data := []struct {
		name       string
		args       []string
		envs       []string
		exitCode   int
		stdout     string
		stderr     string
		stdErrJson []logLine
	}{
		{
			name:     "invalid number of args",
			args:     []string{},
			exitCode: 1,
			// should be no output by default even on errors
			stdout: "",
			stderr: "",
		},
		{
			name:     "invalid number of args - debug enabled",
			args:     []string{},
			envs:     []string{"DD_APM_INSTRUMENTATION_DEBUG=true"},
			exitCode: 1,
			stdErrJson: []logLine{
				{
					Level: "debug",
					Msg:   "starting process",
				},
				{
					Level: "error",
					Msg:   "should have at least 1 arg (subcommand); exiting",
				},
				{
					Level: "debug",
					Msg:   "exiting process",
				},
			},
		},
		{
			name:     "invalid subcommand",
			args:     []string{"unknown_command"},
			envs:     []string{"DD_APM_INSTRUMENTATION_DEBUG=true"},
			exitCode: 1,
			stdErrJson: []logLine{
				{
					Level: "debug",
					Msg:   "starting process",
				},
				{
					Level: "error",
					Msg:   "unknown subcommand",
				},
				{
					Level: "debug",
					Msg:   "exiting process",
				},
			},
		},
		{
			name:     "inject subcommand",
			args:     []string{"inject", "glibc", "/usr/bin/java", "java", "-version"},
			exitCode: 0,
			// no envs expected since java -version shouldn't be instrumented
			stdout: "\x81\xa4envs\x90",
		},
		{
			name:     "bad subcommand",
			args:     []string{"inject", "glibc", "java", "-version"},
			exitCode: 0,
			stdout:   "\x81\xa4envs\x90",
		},
	}
	for _, tt := range data {
		// Run main() in a subprocess to capture the output
		t.Run(tt.name, func(t *testing.T) {
			var outb, errb bytes.Buffer
			cmd := exec.Command(binaryPath, tt.args...)
			cmd.Env = tt.envs
			cmd.Stdout = &outb
			cmd.Stderr = &errb
			err := cmd.Run()
			if err != nil {
				if exitError, ok := err.(*exec.ExitError); ok {
					if exitError.ExitCode() != tt.exitCode {
						t.Fatalf("Expected exit code %d but got %d", tt.exitCode, exitError.ExitCode())
					}
				} else {
					t.Fatalf("Failed to run command: %v", err)
				}
			}

			assert.Equal(t, tt.stdout, outb.String())

			if diff := cmp.Diff(tt.stdout, outb.String()); diff != "" {
				t.Error(diff)
			}

			if tt.stdErrJson != nil {
				// Check the JSON log lines in the stderr
				jsonLogs, err := parseJsonStderr(errb.Bytes())
				if err != nil {
					t.Fatalf("Failed to parse json stderr output %v", err)
				}
				assert.Equal(t, tt.stdErrJson, jsonLogs)
			} else {
				assert.Equal(t, tt.stderr, errb.String())
			}
		})
	}
}

type TestTelemetryClient struct {
}

func (tc TestTelemetryClient) Incr(telemetry.TelemetryInfo, string, float64, []string) {
}

func (tc TestTelemetryClient) Flush(context.Context) error {
	return nil
}

func Test_InjectCmd(t *testing.T) {
	data := []struct {
		name        string
		args        []string
		env         []string
		expectedOut string
		err         error
	}{
		{
			name:        "wrong zero args",
			args:        []string{},
			expectedOut: "\x81\xa4envs\x90",
			err:         fmt.Errorf("invalid number of inject args, at least 2 args (libc, execName, args...) are required; got 0 args"),
		},
		{
			name:        "wrong one arg",
			args:        []string{"glibc"},
			expectedOut: "\x81\xa4envs\x90",
			err:         fmt.Errorf("invalid number of inject args, at least 2 args (libc, execName, args...) are required; got 1 args"),
		},
		{
			name:        "ok libc path",
			args:        []string{"glibc:2.35", "/bin/ls"},
			expectedOut: "\x81\xa4envs\x90",
			err:         preload_go.IgnoreError{Reason: preload_go.IgnoreReasonBuiltinProc},
		},
		{
			name:        "ok libc path args",
			args:        []string{"glibc:2.35", "/bin/ls", "-lah", "/tmp"},
			expectedOut: "\x81\xa4envs\x90",
			err:         preload_go.IgnoreError{Reason: preload_go.IgnoreReasonBuiltinProc},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			r, w, _ := os.Pipe()
			err := InjectCmd(d.args, d.env, w, preload_go.InjectionConfig{}, zap.NewNop(), TestTelemetryClient{})
			w.Close()
			assert.Equal(t, d.err, err)

			var buf bytes.Buffer
			_, err = io.Copy(&buf, r)
			assert.NoError(t, err)
			actual := buf.String()

			assert.Equal(t, d.expectedOut, actual)
		})
	}

}

func Test_writeFile(t *testing.T) {
	data := []struct {
		name        string
		outEnvp     []preload_go.EnvVar
		expectedOut string
	}{
		{
			name:        "all_fields",
			outEnvp:     []preload_go.EnvVar{{Key: "x", Value: "y"}, {Key: "r", Value: "w"}},
			expectedOut: "\x81\xa4envs\x92\x82\xa1k\xc4\x01x\xa1v\xc4\x01y\x82\xa1k\xc4\x01r\xa1v\xc4\x01w",
		},
		{
			name:        "no_env",
			outEnvp:     nil,
			expectedOut: "\x81\xa4envs\x90",
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			r, w, _ := os.Pipe()
			err := writeProcessOutput(w, d.outEnvp)
			assert.NoError(t, err)
			w.Close()

			var buf bytes.Buffer
			io.Copy(&buf, r)
			actual := buf.String()

			assert.Equal(t, d.expectedOut, actual)
		})
	}
}
