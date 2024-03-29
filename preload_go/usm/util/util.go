// Package util contains common utility functions
package util

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	maxParseFileSize = 1024 * 1024
)

// WorkingDirFromEnvs returns the current working dir extracted from the PWD env
func WorkingDirFromEnvs(envs []string) (string, bool) {
	wd := ""
	for _, v := range envs {
		if strings.HasPrefix(v, "PWD=") {
			_, wd, _ = strings.Cut(v, "=")
			break
		}
	}
	return wd, len(wd) > 0
}

// Abs returns the path itself if already absolute or the absolute path by joining cwd with path
func Abs(path string, cwd string) string {
	if filepath.IsAbs(path) || len(cwd) == 0 {
		return path
	}
	return filepath.Join(cwd, path)
}

// CanSafelyParse determines if a file's size is less than the maximum allowed to prevent OOM when parsing.
func CanSafelyParse(filename string) bool {
	fi, err := os.Stat(filename)
	return err == nil && fi.Size() <= maxParseFileSize
}
