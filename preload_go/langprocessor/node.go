package langprocessor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hashicorp/go-version"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/ignoretype"
	"github.com/datadog/preload_go/reader"
)

type Node struct {
	logger *zap.Logger
	ic     InjectConfig

	location *string
}

func NewNodeProcessor(logger *zap.Logger, ic InjectConfig, location *string) *Node {
	return &Node{
		logger:   logger,
		ic:       ic,
		location: location,
	}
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

func (n Node) Ignore(args []string, envs []string) ignoretype.IgnoreType {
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
		return ignoretype.IgnoreTypeNone
	}

	// find package.json, see if already instrumented
	// whatever is the first package.json that we find, we use
	// we keep checking up to the root of the file system
	for curWD := filepath.Clean(wd); len(curWD) > 1; curWD = filepath.Dir(curWD) {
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
			return ignoretype.IgnoreTypeAlreadyInstrumented
		}
		// intentionally ignoring error here
		_ = f.Close()
		return ignoretype.IgnoreTypeNone
	}

	return ignoretype.IgnoreTypeNone
}

const (
	nodeInitJS        = "/node_modules/dd-trace/init.js"
	nodeInitializeMJS = "/node_modules/dd-trace/initialize.mjs"
)

// InstallationLocation returns the location where the tracer library
// is installed on the host file system
func (n *Node) InstallationLocation() string {
	if n.location == nil {
		n.location = ptr(n.ic.findInstallationLocation(
			n.logger,
			"datadog-apm-library-js", nodeInitJS,
			"nodejs", "js",
		))
	}
	return *n.location
}

func (n Node) LanguageSupport(pi ProcessInfo) ([]EnvVar, error) {
	location := n.InstallationLocation()

	// according to INPLAT-136
	if pi.CmdlineLanguage.Version != nil {

		// v >= 20.6.0
		if pi.CmdlineLanguage.Version.GreaterThanOrEqual(version.Must(version.NewVersion("20.6.0"))) {
			return mergedEnvVars(pi.Envs, []envValMerge{
				{
					Name: "NODE_OPTIONS",
					Val:  fmt.Sprintf("--import %s", filepath.Join(location, nodeInitializeMJS)),
					Sep:  " ",
				},
			})
		}

		// 20.6.0 > v >= 16.0.0
		if pi.CmdlineLanguage.Version.LessThan(version.Must(version.NewVersion("20.6.0"))) && pi.CmdlineLanguage.Version.GreaterThanOrEqual(version.Must(version.NewVersion("16.0.0"))) {
			return mergedEnvVars(pi.Envs, []envValMerge{
				{
					Name: "NODE_OPTIONS",
					Val:  fmt.Sprintf("--loader %s", filepath.Join(location, nodeInitializeMJS)),
					Sep:  " ",
				},
			})
		}
	}

	// v < 16.0.0 or no language cmdline args
	return mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name: "NODE_OPTIONS",
			Val:  fmt.Sprintf("--require %s", filepath.Join(location, nodeInitJS)),
			Sep:  " ",
		},
	})
}
