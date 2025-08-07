package process_test

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/datadog/preload_go/process"
)

func TestNewProcess(t *testing.T) {
	cmd := exec.Command("powershell.exe", "-c", "sleep 10000 && echo --password secret --auth_token abc123 ")
	err := cmd.Start()
	require.NoError(t, err)
	defer cmd.Process.Kill()

	pi, err := process.NewProcessInfo(int32(cmd.Process.Pid))
	require.NoError(t, err)
	require.NotNil(t, pi)
	require.Equal(t, int32(cmd.Process.Pid), pi.Pid)
	require.Equal(t, "powershell.exe -c \"sleep 10000 && echo --password ******** --auth_token ******** \"", pi.CommandLine)
}
