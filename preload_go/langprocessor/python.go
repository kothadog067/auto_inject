package langprocessor

import (
	"fmt"
	"strings"

	"github.com/datadog/preload_go/ignoretype"
	"github.com/hashicorp/go-version"

	"go.uber.org/zap"
)

type Python struct {
	logger *zap.Logger
	ic     InjectConfig

	location *string
}

func NewPythonProcessor(logger *zap.Logger, ic InjectConfig, location *string) *Python {
	return &Python{
		logger:   logger,
		ic:       ic,
		location: location,
	}
}

func (p *Python) Version() string {
	return versionForLocation(p.InstallationLocation(), p.logger)
}

func (Python) Name() string {
	return "python"
}

func (p Python) Match(_ string) bool {
	// match done in C
	return true
}

func (Python) Ignore(args []string, envs []string) ignoretype.IgnoreType {
	// check the command line for .py, see if it contains AnsiballZ
	for _, v := range args {
		if strings.HasSuffix(v, ".py") && strings.Contains(v, "AnsiballZ") {
			return ignoretype.IgnoreTypeNotService
		}
	}
	return ignoretype.IgnoreTypeNone
}

func (p *Python) InstallationLocation() string {
	if p.location == nil {
		p.location = ptr(p.ic.findInstallationLocation(
			p.logger,
			"datadog-apm-library-python", "version",
			"python",
		))
	}

	return *p.location
}

// LanguageSupport sets up the environment to make the datadog python library available
func (p *Python) LanguageSupport(pi ProcessInfo) ([]EnvVar, error) {
	if pi.CmdlineLanguage.Version == nil {
		return nil, SkipLanguageSupportError{ReasonTag: "not_python3", Reason: "not Python 3"}
	}

	if pi.CmdlineLanguage.Version.LessThan(version.Must(version.NewVersion("3.7.0"))) {
		return nil, SkipLanguageSupportError{
			ReasonTag: "python_" + pi.CmdlineLanguage.Version.String(),
			Reason:    fmt.Sprintf("python version %s not supported, must be >= 3.7.0", pi.CmdlineLanguage.Version),
		}
	}

	return mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name: "PYTHONPATH",
			Val:  p.InstallationLocation(),
			Sep:  ":",
		},
	})
}
