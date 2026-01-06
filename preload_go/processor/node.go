//go:build linux

package processor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hashicorp/go-version"

	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/inject"

	"go.uber.org/zap"
)

func NewNode(ic inject.Config) *Node {
	return &Node{Config: ic}
}

type Node struct {
	Config inject.Config

	location *string
}

func (n *Node) Version() string {
	return versionForLocation(n.InstallationLocation(), n.Config.Logger)
}

func (Node) Name() string {
	return "nodejs"
}

func (n Node) Ignore(args []string, envs []string) IgnoreType {
	logger := n.Config.Logger
	// check if dd-trace is already installed by looking for node_modules/dd-trace folder
	wd := ""
	for _, v := range envs {
		if strings.HasPrefix(v, "PWD=") {
			_, wd, _ = strings.Cut(v, "=")
			break
		}
	}
	// Fallback: read the parent's current working directory from /proc if PWD is not set
	if wd == "" {
		ppid := os.Getppid()
		cwdPath := fmt.Sprintf("/proc/%d/cwd", ppid)
		if target, err := os.Readlink(cwdPath); err == nil {
			wd = target
			logger.Debug("determined working directory from /proc/ppid/cwd", zap.String("path", wd))
		}
	}
	if wd == "" {
		// don't know the working directory, just quit
		logger.Debug("unable to determine working directory, assuming injection should happen")
		return IgnoreTypeNone
	}

	// check for node_modules/dd-trace folder up the directory tree
	var lastWD string
	for curWD := filepath.Clean(wd); len(curWD) > 1; curWD = filepath.Dir(curWD) {
		// make sure we don't end up in an infinite loop if the curWD is `C:\`
		// unlike linux where it'll be `/`
		if lastWD == curWD {
			break
		}
		lastWD = curWD

		ddTracePath := filepath.Join(curWD, "node_modules", "dd-trace")
		info, err := os.Stat(ddTracePath)
		if err != nil {
			if os.IsNotExist(err) {
				logger.Debug("dd-trace not found", zap.String("path", ddTracePath))
			} else {
				logger.Debug("error checking dd-trace path", zap.String("path", ddTracePath), zap.Error(err))
			}
			continue
		}
		if info.IsDir() {
			logger.Debug("dd-trace found, skipping injection", zap.String("path", ddTracePath))
			return IgnoreTypeAlreadyInstrumented
		}
	}

	return IgnoreTypeNone
}

// InstallationLocation returns the location where the tracer library
// is installed on the host file system
func (n *Node) InstallationLocation() string {
	if n.location == nil {
		n.location = ptr(n.Config.FindInstallationLocation(
			"datadog-apm-library-js", nodeInitJS,
			"nodejs", "js",
		))
	}
	return *n.location
}

func (n Node) LanguageSupport(pi inject.Process) ([]env.Var, error) {
	var (
		support    *nodeOptionsSupport
		location   = n.InstallationLocation()
		logger     = n.Config.Logger
		jsLocation string
	)

	if useESM(pi.Envs) {
		support = n.optsSupport(pi)

		if support != nil {
			jsLocation = filepath.Join(location, support.Path)
			if !fileExists(jsLocation) {
				logger.Debug("file initialize.mjs does not exist, will fallback", zap.String("path", jsLocation))
				support = nil
			}
		}
	}

	if support == nil {
		support = &fallbackNodeOptionsSupport
		jsLocation = filepath.Join(location, support.Path)
		logger.Debug("using init.js path", zap.String("path", jsLocation))
	}

	return env.Merged(pi.Envs, []env.ValMerge{
		{
			Name: "NODE_OPTIONS",
			Val:  fmt.Sprintf("%s %s", support.Key, jsLocation),
			Sep:  " ",
		},
	})
}

func (n Node) optsSupport(pi inject.Process) *nodeOptionsSupport {
	langVersion := pi.CmdlineLanguage.Version

	if langVersion != nil {
		if langVersion.GreaterThanOrEqual(nodeVersion20_6_0) {
			return &moduleSupportedWithImportNodeSupport
		}
		if langVersion.GreaterThanOrEqual(nodeVersion16_0_0) {
			return &moduleSupportedWithLoaderNodeSupport
		}
	}

	return nil
}

const (
	nodeInitJS        = "/node_modules/dd-trace/init.js"
	nodeInitializeMJS = "/node_modules/dd-trace/initialize.mjs"
)

var (
	nodeVersion16_0_0 = version.Must(version.NewVersion("16.0.0"))
	nodeVersion20_6_0 = version.Must(version.NewVersion("20.6.0"))
)

var (
	fallbackNodeOptionsSupport           = nodeOptionsSupport{Key: "--require", Path: nodeInitJS}
	moduleSupportedWithImportNodeSupport = nodeOptionsSupport{Key: "--import", Path: nodeInitializeMJS}
	moduleSupportedWithLoaderNodeSupport = nodeOptionsSupport{Key: "--loader", Path: nodeInitializeMJS}
)

type nodeOptionsSupport struct {
	Key  string
	Path string
}

func useESM(envs []string) bool {
	val, _ := env.GetEnvVar("DD_NODEJS_EXPERIMENTAL_ESM", envs)
	return val == "1" || val == "true"
}
