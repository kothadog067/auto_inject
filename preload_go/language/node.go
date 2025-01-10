package language

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hashicorp/go-version"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/inject"
	"github.com/datadog/preload_go/process"
	"github.com/datadog/preload_go/reader"
)

type Node struct {
	logger *zap.Logger
	ic     inject.Config

	location *string
}

func (n *Node) Version() string {
	return versionForLocation(n.InstallationLocation(), n.logger)
}

func (Node) Name() string {
	return "nodejs"
}

func (n Node) Match(_ string) bool {
	// match done in C
	return true
}

func (n Node) Ignore(args []string, envs []string) IgnoreType {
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
		n.logger.Debug("unable to determine working directory, assuming injection should happen")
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
				n.logger.Debug("package.json not found", zap.String("path", curPkgJson))
			} else {
				n.logger.Debug("error opening package.json", zap.String("path", curPkgJson), zap.Error(err))
			}
			continue
		}
		offset, err := reader.Index(f, `"dd-trace"`)
		if err != nil {
			n.logger.Debug("error reading package.json", zap.String("path", curPkgJson), zap.Error(err))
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
		n.location = ptr(n.ic.FindInstallationLocation(
			n.logger,
			"datadog-apm-library-js", nodeInitJS,
			"nodejs", "js",
		))
	}
	return *n.location
}

func (n Node) LanguageSupport(pi process.Process) ([]env.Var, error) {
	var (
		support    = n.optsSupport(pi)
		location   = n.InstallationLocation()
		jsLocation string
	)

	if support != nil {
		jsLocation = filepath.Join(location, support.Path)
		if !fileExists(jsLocation) {
			n.logger.Debug("path for init js does not exist, will fallback", zap.String("path", jsLocation))
			support = nil
		}
	}

	if support == nil {
		support = &fallbackNodeOptionsSupport
		jsLocation = filepath.Join(location, support.Path)
		n.logger.Debug("using fallback path", zap.String("path", jsLocation))
	}

	return env.Merged(pi.Envs, []env.ValMerge{
		{
			Name: "NODE_OPTIONS",
			Val:  fmt.Sprintf("%s %s", support.Key, jsLocation),
			Sep:  " ",
		},
	})
}

func (n Node) optsSupport(pi process.Process) *nodeOptionsSupport {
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
