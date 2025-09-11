//go:build linux

package nodejs

import (
	"testing"
)

func TestGetInstrumentationDependency(t *testing.T) {
	expected := `"dd-trace"`
	result := GetInstrumentationDependency()
	if result != expected {
		t.Errorf("GetInstrumentationDependency() = %q, expected %q", result, expected)
	}
}