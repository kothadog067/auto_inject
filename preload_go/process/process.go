package process

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/process"
)

// ProcessInfo contains information about a process that was instrumented by the tracer.
type ProcessInfo struct {
	// Pid is the process ID of the process that was instrumented.
	Pid int32 `json:"pid"`
	// CommandLine is the command line of the process that was instrumented.
	CommandLine string `json:"command_line"`
	// CreateTimeMillis is the creation time of the process in milliseconds since epoch.
	CreateTimeMillis int64 `json:"create_time_millis"`
}

// NewProcessInfo creates a new ProcessInfo for the given process ID (pid) by using the gopsutil library.
func NewProcessInfo(pid int32) (*ProcessInfo, error) {
	p, err := process.NewProcess(pid)
	if err != nil {
		return nil, fmt.Errorf("failed to get process info for pid %d: %w", pid, err)
	}

	commandLine, err := p.Cmdline()
	if err != nil {
		return nil, fmt.Errorf("failed to get command line for pid %d: %w", pid, err)
	}
	commandLine = ScrubCommandLine(commandLine)
	commandLine = TruncateCommandLine(commandLine)

	createTimeMillis, err := p.CreateTime()
	if err != nil {
		return nil, fmt.Errorf("failed to get create time for pid %d: %w", pid, err)
	}

	return &ProcessInfo{
		Pid:              pid,
		CommandLine:      commandLine,
		CreateTimeMillis: createTimeMillis,
	}, nil
}

// TruncateCommandLine truncates the command line to a maximum of 255 characters.
// If the command line is longer than 255 characters, it truncates to 252 characters
// and appends "..." as the last 3 characters.
func TruncateCommandLine(cmdline string) string {
	const maxLength = 255
	const ellipsis = "..."

	if len(cmdline) <= maxLength {
		return cmdline
	}

	truncateLength := maxLength - len(ellipsis)
	return cmdline[:truncateLength] + ellipsis
}
