//go:build linux

package memfd_test

import (
	"encoding/json"
	"os"
	"testing"

	gomemfd "github.com/justincormack/go-memfd"
	"github.com/stretchr/testify/require"

	"github.com/datadog/preload_go/memfd"
)

func TestGetMetadata(t *testing.T) {
	tests := []struct {
		name     string
		expected *memfd.MemfdInfo
	}{
		{
			name: "default info",
			expected: &memfd.MemfdInfo{
				RuntimeID:       "abc-123",
				LanguageName:    "go",
				LanguageVersion: "1.20",
			},
		},
		{
			name: "other info",
			expected: &memfd.MemfdInfo{
				RuntimeID:       "abc-456",
				LanguageName:    "python",
				LanguageVersion: "3.10",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mfd := createMetadataFile(t, tt.expected)
			defer mfd.Close()

			m, err := memfd.GetMemfdInfo(int32(os.Getpid()))
			require.NoError(t, err, "unexpected error while getting metadata")

			require.Equal(t, tt.expected.RuntimeID, m.RuntimeID)
		})
	}
}

// createMetadataFile creates a memfd with the metadata and returns it. Don't forget to close it!
func createMetadataFile(t *testing.T, in *memfd.MemfdInfo) *gomemfd.Memfd {
	mfd, err := gomemfd.CreateNameFlags(memfd.MemfdInfoName, gomemfd.Cloexec|gomemfd.AllowSealing)
	require.NoError(t, err)

	data, err := json.Marshal(in)
	require.NoError(t, err)

	_, err = mfd.Write(data)
	require.NoError(t, err)

	return mfd
}
