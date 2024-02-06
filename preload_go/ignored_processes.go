package preload_go

import (
	"github.com/bmatcuk/doublestar/v4"
	"go.uber.org/zap"
)

// UserIgnoredProcesses checks the provided filename against the provided ignore patterns
// Due to this issue: https://github.com/golang/go/issues/11862 we decided to use doublestar instead of filepath.Match
func UserIgnoredProcesses(logger *zap.Logger, check string, ignoredProcessPatterns []string) bool {

	for _, v := range ignoredProcessPatterns {
		match, err := doublestar.PathMatch(v, check)
		if err != nil {
			logger.Error("error matching process", zap.Error(err))
			return false
		}
		if match {
			logger.Debug("Matched process with user defined pattern:", zap.String("process", check), zap.String("pattern", v))
			return true
		}

	}

	return false
}
