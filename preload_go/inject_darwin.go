// go:build darwin

package preload_go

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func getCmdline(pid int) ([]string, error) {
	cmd := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "command=")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return strings.Fields(strings.TrimSpace(string(out))), nil
}

func getEnviron(pid int) ([]string, error) {
	cmd := exec.Command("ps", "eww", "-p", strconv.Itoa(pid))
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(out), "\n")
	if len(lines) < 2 {
		return nil, fmt.Errorf("no output")
	}
	vars := strings.Fields(lines[1])
	return vars[5:], nil // The second line contains command + environment
}

func GetParentCmd(ppid int) (string, error) {
	cmdline, err := getCmdline(ppid)
	if err != nil {
		return "", fmt.Errorf("failed to get parent cmd: %w", err)
	}
	if len(cmdline) > 0 {
		return cmdline[0], nil
	}
	return "", fmt.Errorf("no command found for parent process with pid %d", ppid)
}

func GetParentArgs(ppid int) ([]string, error) {
	return getCmdline(ppid)
}

func GetParentEnvs(ppid int) ([]string, error) {
	return getEnviron(ppid)
}
