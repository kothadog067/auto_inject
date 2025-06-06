package metadata

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// MetadataFdName is the name of the file used to pass metadata between the injector and the target process. This
	// should match MEMFD_METADATA_FILENAME in memfd.h
	MetadataFdName = "dd_inject_info"
)

// Metadata is the structure that holds the metadata for the injector. It is passed to the target process via a memfd.
type Metadata struct {
	// RuntimeID is a unique identifier for the runtime. It is used to identify the injector and the target process.
	RuntimeID string `json:"runtime_id"`
}

// GetMetadata returns the metadata for the injector. It is a singleton, so it will always return the same instance
// read from memfd.
func GetMetadata(pid int) (*Metadata, error) {
	metadataFile, err := findMetadataFile(fmt.Sprintf("/proc/%d/fd", pid))
	if err != nil {
		return nil, fmt.Errorf("failed to find metadata file: %w", err)
	}

	data, err := os.ReadFile(metadataFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read metadata file %s: %w", metadataFile, err)
	}

	metadata := &Metadata{}
	if err := json.Unmarshal(data, metadata); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata from %s: %w", metadataFile, err)
	}

	return metadata, nil
}

func findMetadataFile(fdDir string) (string, error) {
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return "", fmt.Errorf("failed to read fd directory: %w", err)
	}

	for _, entry := range entries {
		fdPath := filepath.Join(fdDir, entry.Name())

		target, err := os.Readlink(fdPath)
		if err != nil {
			continue
		}

		if strings.Contains(target, MetadataFdName) {
			return fdPath, nil
		}
	}

	return "", fmt.Errorf("metadata file %s not found in %s", MetadataFdName, fdDir)
}
