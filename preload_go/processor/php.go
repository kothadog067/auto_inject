package processor

import (
	"fmt"
	"runtime"

	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/inject"
)

func NewPHP(ic inject.Config) *PHP {
	return &PHP{Config: ic}
}

type PHP struct {
	Config inject.Config

	location *string
}

func (PHP) Name() string {
	return "php"
}

func (p *PHP) Version() string {
	return versionForLocation(p.InstallationLocation(), p.Config.Logger)
}

func (p PHP) Match(exeFile string) bool {
	// match done in C
	return true
}

func (*PHP) Ignore(args []string, envs []string) IgnoreType {
	return IgnoreTypeNone
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (p *PHP) InstallationLocation() string {
	if p.location == nil {
		p.location = ptr(p.Config.FindInstallationLocation(
			"datadog-apm-library-php", "version",
			"php",
		))
	}
	return *p.location
}

func (p PHP) LanguageSupport(pi inject.Process) ([]env.Var, error) {
	if pi.CmdlineLanguage.Version != nil {
		if segments := pi.CmdlineLanguage.Version.Segments(); len(segments) > 0 {
			majorVersion := segments[0]
			if majorVersion == 0 {
				p.Config.Logger.Debug("The process potentially uses PHP (e.g. apache2)")
			} else if majorVersion < 7 {
				lang := fmt.Sprintf("php%d", majorVersion)
				return nil, SkipLanguageSupportError{ReasonTag: lang, Reason: lang + " is not supported"}
			}
		}
	}

	pkgRoot := p.InstallationLocation()
	iniScanDirSeparator := ":"
	iniScanDirPath := pkgRoot

	if runtime.GOOS == "windows" {
		iniScanDirSeparator = ";"
	} else if runtime.GOOS == "linux" {
		if pi.Libc.IsMusl() {
			iniScanDirPath += "/linux-musl"
		} else if pi.Libc.IsGlibc() && pi.Libc.AtLeastVersion("2.17") {
			iniScanDirPath += "/linux-gnu"
		} else {
			return nil, fmt.Errorf("PHP support requires musl or glibc >= 2.17. Got %s", string(pi.Libc))
		}
	}

	iniScanDirPath += "/loader"

	mergedVars, err := env.Merged(pi.Envs, []env.ValMerge{
		{
			Name: "PHP_INI_SCAN_DIR",
			Val:  iniScanDirSeparator + iniScanDirPath,
		},
	})
	if err != nil {
		return nil, err
	}

	return append(mergedVars, env.Var{Key: "DD_LOADER_PACKAGE_PATH", Value: pkgRoot}), nil
}
