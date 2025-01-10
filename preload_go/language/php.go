package language

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/hashicorp/go-version"

	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/inject"
	"github.com/datadog/preload_go/process"

	"go.uber.org/zap"
)

type PHP struct {
	logger *zap.Logger
	ic     inject.Config

	location *string
}

func (PHP) Name() string {
	return "php"
}

func (p *PHP) Version() string {
	return versionForLocation(p.InstallationLocation(), p.logger)
}

func (p PHP) Match(exeFile string) bool {
	baseName := filepath.Base(exeFile)
	for _, s := range []string{"apache", "apache2", "httpd", "frankenphp"} {
		if s == baseName {
			return true
		}
	}
	return strings.HasPrefix(baseName, "php")
}

func (*PHP) Ignore(args []string, envs []string) IgnoreType {
	return IgnoreTypeNone
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (p *PHP) InstallationLocation() string {
	if p.location == nil {
		p.location = ptr(p.ic.FindInstallationLocation(
			p.logger,
			"datadog-apm-library-php", "version",
			"php",
		))
	}
	return *p.location
}

func (p PHP) LanguageSupport(pi process.Process) ([]env.Var, error) {
	if pi.CmdlineLanguage.Version != nil {
		if pi.CmdlineLanguage.Version.LessThan(version.Must(version.NewVersion("7.0.0"))) {
			return nil, SkipLanguageSupportError{ReasonTag: "php5", Reason: "PHP 5 is not supported"}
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
