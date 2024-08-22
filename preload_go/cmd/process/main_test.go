package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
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

//go:embed testdata/library_entrypoint_telemetry_abort.json
var telemetryAbortInput []byte

// func Test_CLI(t *testing.T) {
// 	tmpDir := t.TempDir()
// 	binaryPath := filepath.Join(tmpDir, "main")
// 	cmd := exec.Command("go", "build", "-o", binaryPath, "main.go")
// 	if err := cmd.Run(); err != nil {
// 		t.Fatalf("Failed to build main.go: %v", err)
// 	}

// 	data := []struct {
// 		name       string
// 		args       []string
// 		envs       []string
// 		exitCode   int
// 		stdin      string
// 		stdout     string
// 		stderr     string
// 		stdErrJson []logLine
// 	}{
// 		{
// 			name:     "invalid number of args",
// 			args:     []string{},
// 			exitCode: 1,
// 			// should be no output by default even on errors
// 			stdout: "",
// 			stderr: "",
// 		},
// 		{
// 			name:     "invalid number of args - debug enabled",
// 			args:     []string{},
// 			envs:     []string{"DD_APM_INSTRUMENTATION_DEBUG=true"},
// 			exitCode: 1,
// 			stdErrJson: []logLine{
// 				{
// 					Level: "debug",
// 					Msg:   "starting process",
// 				},
// 				{
// 					Level: "error",
// 					Msg:   "should have at least 1 arg (subcommand); exiting",
// 				},
// 				{
// 					Level: "debug",
// 					Msg:   "exiting process",
// 				},
// 			},
// 		},
// 		{
// 			name:     "invalid subcommand",
// 			args:     []string{"unknown_command"},
// 			envs:     []string{"DD_APM_INSTRUMENTATION_DEBUG=true"},
// 			exitCode: 1,
// 			stdErrJson: []logLine{
// 				{
// 					Level: "debug",
// 					Msg:   "starting process",
// 				},
// 				{
// 					Level: "error",
// 					Msg:   "unknown subcommand",
// 				},
// 				{
// 					Level: "debug",
// 					Msg:   "exiting process",
// 				},
// 			},
// 		},
// 		{
// 			name:     "inject subcommand",
// 			args:     []string{"inject", "glibc", "java", "-version"},
// 			exitCode: 0,
// 			// no envs expected since java -version shouldn't be instrumented
// 			stdout: "\x81\xa4envs\x90",
// 		},
// 		{
// 			name:     "library_entrypoint subcommand no args",
// 			args:     []string{"library_entrypoint"},
// 			exitCode: 0,
// 			stdout:   "",
// 		},
// 		{
// 			name:     "library_entrypoint subcommand stdin json",
// 			args:     []string{"library_entrypoint"},
// 			exitCode: 0,
// 			stdin:    string(telemetryAbortInput),
// 			stdout:   "",
// 		},
// 		{
// 			name:     "library_entrypoint subcommand bad stdin json",
// 			args:     []string{"library_entrypoint"},
// 			exitCode: 1,
// 			stdin:    "not valid json",
// 			stdout:   "",
// 		},
// 		{
// 			name:     "library_entrypoint subcommand bad arg json",
// 			args:     []string{"library_entrypoint", "<this should be json>"},
// 			exitCode: 1,
// 			stdout:   "",
// 		},
// 	}
// 	for _, tt := range data {
// 		// Run main() in a subprocess to capture the output
// 		t.Run(tt.name, func(t *testing.T) {
// 			var outb, errb bytes.Buffer
// 			cmd := exec.Command(binaryPath, tt.args...)
// 			cmd.Env = tt.envs
// 			cmd.Stdout = &outb
// 			cmd.Stderr = &errb
// 			if tt.stdin != "" {
// 				cmd.Stdin = bytes.NewBufferString(tt.stdin)
// 			}
// 			err := cmd.Run()
// 			if err != nil {
// 				if exitError, ok := err.(*exec.ExitError); ok {
// 					if exitError.ExitCode() != tt.exitCode {
// 						t.Fatalf("Expected exit code %d but got %d", tt.exitCode, exitError.ExitCode())
// 					}
// 				} else {
// 					t.Fatalf("Failed to run command: %v", err)
// 				}
// 			}

// 			assert.Equal(t, tt.stdout, outb.String())

// 			if diff := cmp.Diff(tt.stdout, outb.String()); diff != "" {
// 				t.Error(diff)
// 			}

// 			if tt.stdErrJson != nil {
// 				// Check the JSON log lines in the stderr
// 				jsonLogs, err := parseJsonStderr(errb.Bytes())
// 				if err != nil {
// 					t.Fatalf("Failed to parse json stderr output %v", err)
// 				}
// 				assert.Equal(t, tt.stdErrJson, jsonLogs)
// 			} else {
// 				assert.Equal(t, tt.stderr, errb.String())
// 			}
// 		})
// 	}
// }
