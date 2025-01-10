package language

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/inject"
	"github.com/datadog/preload_go/process"

	"go.uber.org/zap"
)

type Ruby struct {
	logger *zap.Logger
	ic     inject.Config

	location *string
}

func (r *Ruby) Version() string {
	return versionForLocation(r.InstallationLocation(), r.logger)
}

func (Ruby) Name() string {
	return "ruby"
}

func (r Ruby) Match(exeFile string) bool {
	baseName := filepath.Base(exeFile)
	if strings.HasPrefix(baseName, "ruby") {
		suffix := baseName[4:]
		return validVersion(suffix)
	}
	return false
}

func (Ruby) Ignore(args []string, envs []string) IgnoreType {
	return IgnoreTypeNone
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (r *Ruby) InstallationLocation() string {
	if r.location == nil {
		r.location = ptr(r.ic.FindInstallationLocation(
			r.logger,
			"datadog-apm-library-ruby", "host_inject.rb",
			"ruby",
		))
	}

	return *r.location
}

// LanguageSupport sets up the environment to make the datadog ruby library available
func (r Ruby) LanguageSupport(pi process.Process) ([]env.Var, error) {
	/*
		GEM_PATH isn't set here. Instead, it's set in the host_inject.rb file. The following lines should be present:
			Gem.paths = {
			  'GEM_PATH' => "/opt/datadog/apm/library/ruby:/opt/datadog/apm/library/ruby/#{RUBY_VERSION.split('.')[0..1].join('.')}:#{ENV['GEM_PATH']}"
			}

			ENV['GEM_PATH']=Gem.path.join(":")
	*/

	var (
		path              string
		found             bool
		possibleLocations = []string{"auto_inject", "host_inject"}
	)

	rootDir := r.InstallationLocation()
	for _, fileName := range possibleLocations {
		path = filepath.Join(rootDir, fileName)
		if _, err := os.Stat(path + ".rb"); err == nil {
			found = true
			break
		}
	}

	if !found {
		return nil, fmt.Errorf(
			"could not find ruby inject file checked=[%v] in root=%s",
			possibleLocations,
			rootDir,
		)
	}

	return env.Merged(pi.Envs, []env.ValMerge{
		{
			Name: "RUBYOPT",
			Val:  "-r" + path,
			Sep:  " ",
		},
	})
}
