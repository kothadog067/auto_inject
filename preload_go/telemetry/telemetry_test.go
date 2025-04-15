package telemetry

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestTelemtetryDefaultClientConstructor(t *testing.T) {
	client := NewDefaultClient(zap.NewNop())
	require.NotNil(t, client)
	_, ok := client.(*bufferedClient)
	require.True(t, ok, "Expected *bufferedClient, got %T", client)

	t.Setenv("DD_INSTRUMENTATION_TELEMETRY_ENABLED", "false")
	client = NewDefaultClient(zap.NewNop())
	require.NotNil(t, client)
	_, ok = client.(*noopClient)
	require.True(t, ok, "Expected *noopClient, got %T", client)
}
