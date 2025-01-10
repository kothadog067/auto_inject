package preload_go

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"go.uber.org/zap"
)

// allLangProcessors is all of the supported languages in the injector.
var allLangProcessors = []LangProcessor{
	&Python{},
	&Node{},
	&PHP{},
	&Ruby{},
	&DotNet{},
	&Java{},
}

type LangProcessor interface {
	// LanguageSupport returns a slice of environment variables that are needed to enable language support
	LanguageSupport(pi ProcessInfo) ([]EnvVar, error)

	// Name returns the name of the processor used for telemetry, identification, etc.
	Name() string

	// Returns true if the process is a match for this language
	Match(exeFile string) bool

	// InstallationLocation returns the location where the tracer library is
	// installed on the host file system.
	InstallationLocation() string
	Version() string
	Ignore(args []string, envs []string) IgnoreType
}

func mergeEnvVar(key, valA, valB string, sep string, maxlen int, prepend bool) (string, error) {
	if maxlen > 0 && len(valA)+len(sep)+len(valB) > maxlen {
		return "", fmt.Errorf("env var %s is too long to merge", key)
	}
	if prepend {
		return strings.Join([]string{valB, valA}, sep), nil
	}
	return strings.Join([]string{valA, valB}, sep), nil
}

type envValMerge struct {
	Name, Val, Sep string
	// if true, replace the value entirely if it already exists, rather than merging
	Prepend bool
	MaxLen  int
}

func mergedEnvVars(envs []string, toMerge []envValMerge) ([]EnvVar, error) {
	mergedEnvs := make([]EnvVar, 0, len(toMerge))
	for _, v := range toMerge {
		prevVal, ok := getEnvVar(v.Name, envs)
		if !ok {
			mergedEnvs = append(mergedEnvs, EnvVar{Key: v.Name, Value: v.Val})
			continue
		}
		mergedVal, err := mergeEnvVar(v.Name, prevVal, v.Val, v.Sep, v.MaxLen, v.Prepend)
		if err != nil {
			return nil, err
		}
		mergedEnvs = append(mergedEnvs, EnvVar{Key: v.Name, Value: mergedVal})
	}

	return mergedEnvs, nil
}

func getEnvVar(key string, envs []string) (string, bool) {
	for _, v := range envs {
		if strings.HasPrefix(v, key+"=") {
			return strings.TrimPrefix(v, key+"="), true
		}
	}

	return "", false
}

func validVersion(str string) bool {
	if len(str) == 0 {
		return true
	}
	parts := strings.Split(str, ".")
	for _, v := range parts {
		for _, c := range v {
			if !unicode.IsNumber(c) {
				return false
			}
		}
	}

	return true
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

func findUpdaterInstallationLocation(installerBasePath string, pkgName string, pkgFile string) (string, error) {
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

func versionForLocation(location string, logger *zap.Logger) string {
	fileName := filepath.Join(location, "version")
	data, err := os.ReadFile(fileName)
	if err != nil {
		logger.Debug("error reading version file", zap.String("file", fileName), zap.Error(err))
		return ""
	}

	return string(data)
}

func ptr[T any](t T) *T {
	return &t
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil || !errors.Is(err, os.ErrNotExist)
}
