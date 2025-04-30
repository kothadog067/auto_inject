package reno

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChangelogFormat(t *testing.T) {
	changelog := `
# Release Notes

## Unreleased

### New Features

  - Add support for distribution metrics in the C telemetry client.

<!-- end list -->

  - Honor the <span class="title-ref">DD\_INSTRUMENTATION\_TELEMETRY\_ENABLED</span> environment variable to disable telemetry.

## v0.37.0

### New Features

  - Make the telemetry more precise in case of errors in the preload library.

## v0.36.0

### New Features

  - Add telemetry directly from the preload library

<!-- end list -->

  - \[libinject\] Add support for <span class="title-ref">DD\_TRACE\_AGENT\_URL</span> to configure the agent URL. Also add <span class="title-ref">injector\_version</span> and <span class="title-ref">platform</span> tags.

### Security Issues

  - Update Go dependencies to the latest versions.

### Other Notes

  - Add a new exit code to detect a timeout when no output has been written.

`

	formatted, err := formatChangelog(changelog, "v0.38.0")
	assert.Nil(t, err)
	assert.Equal(t, `## 🚀 v0.38.0

### ✨ New Features

  - Add support for distribution metrics in the C telemetry client.
  - Honor the DD_INSTRUMENTATION_TELEMETRY_ENABLED environment variable to disable telemetry.
`, formatted)
}
