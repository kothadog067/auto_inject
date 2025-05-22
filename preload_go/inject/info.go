package inject

import (
	"github.com/hashicorp/go-version"
)

type CmdlineLanguage struct {
	Language string
	Version  *version.Version
}

type Process struct {
	FileName        string
	Args            []string
	Envs            []string
	Libc            LibC
	CmdlineLanguage CmdlineLanguage
	RuntimeID       string
}
