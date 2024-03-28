// Package nodejsparser wraps functions to guess service name for node applications
package nodejsparser

import (
	"os"
	"path"
	"path/filepath"

	"github.com/valyala/fastjson"
)

const (
	maxParseFileSize = 1024 * 1024
)

// FindNameFromNearestPackageJSON finds the package.json walking up from the absFilePath.
// if a package.json is found, returns the value of the field name if declared
func FindNameFromNearestPackageJSON(absFilePath string) (string, bool) {
	current := filepath.Dir(absFilePath)
	up := filepath.Dir(current)
	for run := true; run; run = current != up {
		value, ok := maybeExtractServiceName(filepath.Join(current, "package.json"))
		if ok {
			return value, ok && len(value) > 0
		}
		current = up
		up = path.Dir(current)
	}
	value, ok := maybeExtractServiceName(filepath.Join(current, "package.json")) // this is for the root folder
	return value, ok && len(value) > 0

}

// maybeExtractServiceName return true if a package.json has been found and eventually the value of its name field inside.
func maybeExtractServiceName(filename string) (string, bool) {
	if !canSafelyParse(filename) {
		return "", false
	}
	bytes, err := os.ReadFile(filename)
	if err != nil {
		return "", false
	}
	value := fastjson.GetString(bytes, "name")
	return value, true
}

// canSafelyParse determines if a file's size is less than the maximum allowed to prevent OOM when parsing.
func canSafelyParse(filename string) bool {
	fi, err := os.Stat(filename)
	return err == nil && fi.Size() <= maxParseFileSize
}
