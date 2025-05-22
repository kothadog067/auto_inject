package inject

import (
	"os"
	"path/filepath"

	"github.com/datadog/preload_go/telemetry"

	"go.uber.org/zap"
)

type Config struct {
	InstallerPackagePath     string
	DebRpmPackagePath        string
	ImmediateTelemetry       bool
	Platform                 telemetry.Platform
	ShortcutDefaultDenyLists bool
	RuntimeID                string

	Logger *zap.Logger
}

func (ic Config) FindInstallationLocation(
	pkgName, fileName string,
	debPackageDirs ...string,
) string {
	logger := ic.Logger
	path, err := FindUpdaterInstallationLocation(
		ic.InstallerPackagePath,
		pkgName,
		fileName,
	)
	if err == nil {
		logger.Debug("using oci path", zap.String("path", path))
		return path
	}

	if !os.IsNotExist(err) {
		logger.Debug("error evaluating oci path", zap.Error(err))
	}

	for _, packagePath := range debPackageDirs {
		path = filepath.Join(ic.DebRpmPackagePath, packagePath)
		_, err := os.Stat(path)
		if err == nil {
			ic.Logger.Debug("using deb/rpm path", zap.String("path", path))
			return path
		}
	}

	return path
}

func FindUpdaterInstallationLocation(installerBasePath string, pkgName string, pkgFile string) (string, error) {
	baseLoc := filepath.Join(installerBasePath, pkgName)
	expLnPath := filepath.Join(baseLoc, "experiment")
	expPath, err := resolveAndCheckUpdaterSymLink(expLnPath, pkgFile)
	if err != nil {
		stableLnPath := filepath.Join(baseLoc, "stable")
		stablePath, err := resolveAndCheckUpdaterSymLink(stableLnPath, pkgFile)
		if err != nil {
			return "", err
		}
		return stablePath, nil
	}
	return expPath, nil
}

// resolveAndCheckUpdaterSymLink resolves the symlink and checks if a given file (relative) in the package exists
func resolveAndCheckUpdaterSymLink(path string, pkgFile string) (string, error) {
	if _, err := os.Stat(path); err != nil {
		return "", err
	}
	resolvedPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	// TODO: we need a lock file to ensure that the updater does not GC the package
	//       after we find it (and before the application ends up using it)
	_, err = os.Stat(resolvedPath)
	if err != nil {
		return "", nil
	}

	_, err = os.Stat(filepath.Join(resolvedPath, pkgFile))
	if err != nil {
		return "", nil
	}
	return resolvedPath, nil
}
