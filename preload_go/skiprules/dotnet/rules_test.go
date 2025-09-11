//go:build linux

package dotnet

import (
	"testing"
)

func TestCheckBareCommand(t *testing.T) {
	testCases := []struct {
		name     string
		args     []string
		expected bool
	}{
		{
			name:     "Bare dotnet command",
			args:     []string{"dotnet"},
			expected: true,
		},
		{
			name:     "Dotnet with subcommand",
			args:     []string{"dotnet", "run"},
			expected: false,
		},
		{
			name:     "Dotnet with multiple args",
			args:     []string{"dotnet", "build", "MyApp.csproj"},
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := CheckBareCommand(tc.args)
			if result != tc.expected {
				t.Errorf("CheckBareCommand(%v) = %v, expected %v", tc.args, result, tc.expected)
			}
		})
	}
}

func TestCheckIgnoreSubcommand(t *testing.T) {
	testCases := []struct {
		name        string
		args        []string
		expectIgnore bool
		expectMatch string
	}{
		{
			name:        "Build subcommand",
			args:        []string{"dotnet", "build"},
			expectIgnore: true,
			expectMatch: "build",
		},
		{
			name:        "Clean subcommand",
			args:        []string{"dotnet", "clean"},
			expectIgnore: true,
			expectMatch: "clean",
		},
		{
			name:        "Restore subcommand",
			args:        []string{"dotnet", "restore"},
			expectIgnore: true,
			expectMatch: "restore",
		},
		{
			name:        "Publish subcommand",
			args:        []string{"dotnet", "publish"},
			expectIgnore: true,
			expectMatch: "publish",
		},
		{
			name:        "Run subcommand (not ignored)",
			args:        []string{"dotnet", "run"},
			expectIgnore: false,
			expectMatch: "",
		},
		{
			name:        "Execute dll (not ignored)",
			args:        []string{"dotnet", "MyApp.dll"},
			expectIgnore: false,
			expectMatch: "",
		},
		{
			name:        "No subcommand",
			args:        []string{"dotnet"},
			expectIgnore: false,
			expectMatch: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ignore, match := CheckIgnoreSubcommand(tc.args)
			if ignore != tc.expectIgnore {
				t.Errorf("CheckIgnoreSubcommand(%v) ignore = %v, expected %v", tc.args, ignore, tc.expectIgnore)
			}
			if match != tc.expectMatch {
				t.Errorf("CheckIgnoreSubcommand(%v) match = %q, expected %q", tc.args, match, tc.expectMatch)
			}
		})
	}
}

func TestCheckProfilerEnvVars(t *testing.T) {
	testCases := []struct {
		name     string
		envs     []string
		expected bool
	}{
		{
			name: "Both profiler vars set",
			envs: []string{
				"CORECLR_ENABLE_PROFILING=1",
				"CORECLR_PROFILER_PATH=/opt/datadog/Datadog.Trace.ClrProfiler.Native.so",
			},
			expected: true,
		},
		{
			name: "Only enable profiling set",
			envs: []string{
				"CORECLR_ENABLE_PROFILING=1",
			},
			expected: false,
		},
		{
			name: "Only profiler path set",
			envs: []string{
				"CORECLR_PROFILER_PATH=/opt/datadog/Datadog.Trace.ClrProfiler.Native.so",
			},
			expected: false,
		},
		{
			name: "Profiling disabled",
			envs: []string{
				"CORECLR_ENABLE_PROFILING=0",
				"CORECLR_PROFILER_PATH=/opt/datadog/Datadog.Trace.ClrProfiler.Native.so",
			},
			expected: false,
		},
		{
			name:     "No profiler vars",
			envs:     []string{"PATH=/usr/bin", "HOME=/home/user"},
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := CheckProfilerEnvVars(tc.envs)
			if result != tc.expected {
				t.Errorf("CheckProfilerEnvVars(%v) = %v, expected %v", tc.envs, result, tc.expected)
			}
		})
	}
}

func TestGetInstrumentationMarker(t *testing.T) {
	expected := "Datadog.Trace.ClrProfiler.Native"
	result := GetInstrumentationMarker()
	if result != expected {
		t.Errorf("GetInstrumentationMarker() = %q, expected %q", result, expected)
	}
}