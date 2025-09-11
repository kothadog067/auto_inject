//go:build linux

package nodejs

const nodejsInstrumentationDependency = "dd-trace"

// GetInstrumentationDependency returns the Node.js dependency to check for
func GetInstrumentationDependency() string {
	return `"` + nodejsInstrumentationDependency + `"`
}