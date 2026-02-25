//go:build linux

package processor

import (
	"os"
	"path/filepath"

	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/inject"
)

func NewGo(ic inject.Config) *Go {
	return &Go{Config: ic}
}

type Go struct {
	Config inject.Config

	location *string
}

func (Go) Version() string {
	// No language-specific package is injected for Go today, so there is no
	// tracer version file to read from the filesystem.
	return ""
}

func (Go) Name() string {
	return "go"
}

func (Go) Ignore(args []string, envs []string) IgnoreType {
	return IgnoreTypeNone
}

func (g *Go) InstallationLocation() string {
	if g.location == nil {
		location := filepath.Dir(os.Args[0])
		g.location = ptr(location)
	}

	return *g.location
}

func (Go) LanguageSupport(pi inject.Process) ([]env.Var, error) {
	// Go currently has detection-only support in the injector:
	// no language-specific environment variables are required.
	return nil, nil
}
