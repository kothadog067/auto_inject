// Package version provides the version of the injector so that it can be reused in other packages.
package version

const (
	// InjectorName is the a common name for the injector used in telemetry and metadata.
	InjectorName = "injector"
)

// InjectorVersion is the version of the injector which is set at build time.
var InjectorVersion = "unknown"
