//go:build linux

package oci

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMaintainSpec(t *testing.T) {
	files := []string{
		"config.clone3.json",
	}

	for _, f := range files {
		inputSpecPath := filepath.Join("testdata", "input", f)

		spec := NewFileSpec(inputSpecPath)

		spec.Spec, _ = spec.Load()

		outputSpecPath := filepath.Join("testdata", "output", f)
		spec.path = outputSpecPath
		err := spec.Flush()
		require.NoError(t, err)

		inputContents, err := os.ReadFile(inputSpecPath)
		require.NoError(t, err)

		outputContents, err := os.ReadFile(outputSpecPath)
		require.NoError(t, err)

		require.JSONEq(t, string(inputContents), string(outputContents))
	}
}
