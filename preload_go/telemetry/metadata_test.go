package telemetry_test

import (
	"os/exec"
	"testing"
	"time"

	"github.com/datadog/preload_go/telemetry"
	"github.com/stretchr/testify/require"
)

func TestNewInjectorMetadata(t *testing.T) {
	// Create a new InjectorMetadata instance
	meta := telemetry.NewInjectorMetadata(
		telemetry.ResultSuccess,
		telemetry.ResultClassLanguageUnknown,
		"the injector could not detect a supported language",
	)

	// Check the default values
	require.Equal(t, "injector", meta.Component)
	require.Equal(t, "unknown", meta.ComponentVersion)
	require.Equal(t, telemetry.ComponentTypeInjector, meta.ComponentType)
	require.Equal(t, telemetry.ResultSuccess, meta.Result)
	require.Equal(t, "the injector could not detect a supported language", meta.ResultReason)
	require.Equal(t, telemetry.ResultClassLanguageUnknown, meta.ResultClass)
	require.Greater(t, meta.ProcessID, int32(0), "process ID should be greater than 0")
	require.Greater(t, meta.ProcessCreateTime, int64(0), "process create time should be greater than 0")
}

func TestNewTracerMetadata(t *testing.T) {
	// Start a simple process (sleep 10 seconds)
	cmd := exec.Command("sleep", "10")
	err := cmd.Start()
	require.NoError(t, err, "failed to start process")

	// Ensure process is cleaned up no matter what
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}()

	// Give a tiny bit of time to ensure process has started properly
	time.Sleep(100 * time.Millisecond)

	// Prepare metadata
	meta := telemetry.NewTracerMetadata(int32(cmd.Process.Pid)).
		WithComponent("python").
		WithComponentVersion("3.5.1").
		WithResult("skipped").
		WithResultReason("the ddtrace package was already present").
		WithResultClass("already_instrumented")

	// Check metadata
	require.Equal(t, "python", meta.Component)
	require.Equal(t, "3.5.1", meta.ComponentVersion)
	require.Equal(t, telemetry.ComponentTypeTracer, meta.ComponentType)
	require.Equal(t, telemetry.ResultSkipped, meta.Result)
	require.Equal(t, "the ddtrace package was already present", meta.ResultReason)
	require.Equal(t, telemetry.ResultClassAlreadyInstrumented, meta.ResultClass)
	require.Equal(t, int32(cmd.Process.Pid), meta.ProcessID)
	require.Greater(t, meta.ProcessCreateTime, int64(0), "process create time should be greater than 0")
}
