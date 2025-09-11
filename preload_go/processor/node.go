//go:build linux

package processor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hashicorp/go-version"

	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/inject"
	"github.com/datadog/preload_go/reader"
	"github.com/datadog/preload_go/skiprules/nodejs"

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
	// check package.json, see if it has dd-trace in it.
	// first find it
	wd := ""
	for _, v := range envs {
		if strings.HasPrefix(v, "PWD=") {
			_, wd, _ = strings.Cut(v, "=")
			break
		}
	}
	if wd == "" {
		// don't know the working directory, just quit
		logger.Debug("unable to determine working directory, assuming injection should happen")
		return IgnoreTypeNone
	}

	// find package.json, see if already instrumented
	// whatever is the first package.json that we find, we use
	// we keep checking up to the root of the file system
	var lastWD string
	for curWD := filepath.Clean(wd); len(curWD) > 1; curWD = filepath.Dir(curWD) {
		// make sure we don't end up in an infinite loop if the curWD is `C:\`
		// unlike linux where it'll be `/`
		if lastWD == curWD {
			break
		}
		lastWD = curWD

		curPkgJson := curWD + string(filepath.Separator) + "package.json"
		f, err := os.Open(curPkgJson)
		// this error means the file isn't there, so check parent directory
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				logger.Debug("package.json not found", zap.String("path", curPkgJson))
			} else {
				logger.Debug("error opening package.json", zap.String("path", curPkgJson), zap.Error(err))
			}
			continue
		}
		// Use skip rules for dependency name
		searchString := nodejs.GetInstrumentationDependency()
		
		offset, err := reader.Index(f, searchString)
		if err != nil {
			logger.Debug("error reading package.json", zap.String("path", curPkgJson), zap.Error(err))
			_ = f.Close()
			continue
		}
		if offset != -1 {
			_ = f.Close()
			return IgnoreTypeAlreadyInstrumented
		}
		// intentionally ignoring error here
		_ = f.Close()
		return IgnoreTypeNone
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
