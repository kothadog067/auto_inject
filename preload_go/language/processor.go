package language

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/process"

	"go.uber.org/zap"
)

// All is all of the supported languages in the injector.
var All = []LangProcessor{
	&Python{},
	&Node{},
	&PHP{},
	&Ruby{},
	&DotNet{},
	&Java{},
}

type LangProcessor interface {
	// LanguageSupport returns a slice of environment variables that are needed to enable language support
	LanguageSupport(pi process.Process) ([]env.Var, error)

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
