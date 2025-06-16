package inject

import (
	"strings"

	"github.com/hashicorp/go-version"
)

func LibCFromString(libcVersion string) LibC {
	if libcVersion == "musl" {
		return LibC("musl:")
	} else if libcVersion == "darwin" {
		return LibC("darwin:")
	}

	return LibC(strings.Replace(libcVersion, " ", ":", 1))
}

type LibC string

func (l LibC) IsMusl() bool {
	return strings.HasPrefix(string(l), "musl")
}

func (l LibC) IsDarwin() bool {
	return strings.HasPrefix(string(l), "darwin")
}

func (l LibC) IsGlibc() bool {
	return strings.HasPrefix(string(l), "glibc")
}

func (l LibC) Version() string {
	parts := strings.SplitN(string(l), ":", 2)
	if len(parts) < 2 {
		return ""
	}
	return parts[1]
}

func (l LibC) AtLeastVersion(min string) bool {
	minVer, err := version.NewVersion(min)
	if err != nil {
		return false
	}
	return l.AtLeastVersionByVersion(minVer)
}

func (l LibC) AtLeastVersionByVersion(minVer *version.Version) bool {
	curVer, err := version.NewVersion(l.Version())
	if err != nil {
		return false
	}

	return curVer.GreaterThanOrEqual(minVer)
}
