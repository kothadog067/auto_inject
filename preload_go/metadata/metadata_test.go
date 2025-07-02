package metadata_test

import (
	"os"
	"testing"

	"github.com/datadog/preload_go/metadata"
	"github.com/stretchr/testify/require"
)

func TestSetMetadataResult(t *testing.T) {
	im := metadata.NewForwarderMetadata(int32(os.Getpid()), "test_tracer", "1.0.0")
	im.SetResult(metadata.ResultSuccess, metadata.ResultClassSuccess, "test_reason")

	require.Equal(t, metadata.ResultSuccess, im.Result)
}
