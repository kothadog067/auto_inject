// Package nodejs wraps functions to guess service name for node applications
package nodejs

import (
	"os"
	"path"
	"path/filepath"

	"github.com/datadog/preload_go/usm/util"

	"github.com/valyala/fastjson"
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
	// using a limit reader won't be useful here because we cannot parse incomplete json
	// Hence it's better to check against the file size and avoid to allocate memory for a non-parseable content
	if !util.CanSafelyParse(filename) {
		return "", false
	}
	bytes, err := os.ReadFile(filename)
	if err != nil {
		return "", false
	}
	value := fastjson.GetString(bytes, "name")
	return value, true
}
