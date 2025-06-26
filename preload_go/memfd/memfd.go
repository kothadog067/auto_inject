package memfd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// MemfdInfoName is the name of the file used to pass metadata between the injector and the target process. This
	// should match MEMFD_METADATA_FILENAME in memfd.h
	MemfdInfoName = "dd_inject_info"
)

// MemfdInfo is the structure that holds the metadata for the injector. It is passed to the target process via a memfd.
type MemfdInfo struct {
	// RuntimeID is a unique identifier for the runtime. It is used to identify the injector and the target process.
	RuntimeID string `json:"runtime_id"`
	// LanguageName is the name of the language dectected by the injector.
	LanguageName string `json:"language_name"`
	// LanguageVersion is the version of the language determined by the injector.
	LanguageVersion string `json:"language_version"`
}

// GetMemfdInfo returns the metadata for the injector.
func GetMemfdInfo(pid int32) (*MemfdInfo, error) {
	metadataFile, err := findMetadataFile(fmt.Sprintf("/proc/%d/fd", pid))
	if err != nil {
		return nil, fmt.Errorf("failed to find metadata file: %w", err)
	}

	data, err := os.ReadFile(metadataFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read metadata file %s: %w", metadataFile, err)
	}

	metadata := &MemfdInfo{}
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

		if strings.Contains(target, MemfdInfoName) {
			return fdPath, nil
		}
	}

	return "", fmt.Errorf("metadata file %s not found in %s", MemfdInfoName, fdDir)
}
