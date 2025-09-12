package process_test

import (
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/datadog/preload_go/process"
)

func TestNewProcess(t *testing.T) {
	cmd := exec.Command("bash", "-c", "sleep 10 && echo --password secret --auth_token abc123")
	// let us manage the process group
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	err := cmd.Start()
	require.NoError(t, err)

	// Kill the process group at the end of the test
	pgid, err := syscall.Getpgid(cmd.Process.Pid)
	require.NoError(t, err)
	defer syscall.Kill(-pgid, syscall.SIGSTOP)

	// Give time for the process to start
	// Otherwise sometimes the process info are not available yet
	time.Sleep(100 * time.Millisecond)

	pi, err := process.NewProcessInfo(int32(cmd.Process.Pid))
	require.NoError(t, err)
	require.NotNil(t, pi)
	require.Equal(t, int32(cmd.Process.Pid), pi.Pid)
	require.Equal(t, "bash -c sleep 10 && echo --password ******** --auth_token ********", pi.CommandLine)
}
