//go:build linux

package k8s

import (
	"os"
	"slices"
	"strconv"
	"strings"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/common"
	"github.com/datadog/preload_go/processor"
	"github.com/datadog/preload_go/telemetry/series"
)

const (
	envKeyLanguagesDetected                 = "DD_INSTRUMENTATION_LANGUAGES_DETECTED"
	envKeyLanguageDetectionInjectionEnabled = "DD_INSTRUMENTATION_LANGUAGE_DETECTION_INJECTION_ENABLED"

	languageDetectionMetricName = "inject.language_detection"
)

// envLookupFunc is the signature of os.LookupEnv,
// and is used for testing an injected environment.
//
// See [GetAgentLanguagesDetectedFromEnv]
type envLookupFunc func(string) (string, bool)

// AgentLanguagesDetected represents any process->cluster-agent propagated
// languages from the language detection feature.
type AgentLanguagesDetected struct {
	Languages []string
	Injected  bool
}

// TelemetryMetrics emits the metrics we are going to submit to the
// telemetry client.
func (e *AgentLanguagesDetected) TelemetryMetrics() []series.Series {
	if e == nil {
		return nil
	}

	var (
		langs   = strings.Join(e.Languages, "-")
		enabled = strconv.FormatBool(e.Injected)
		tags    = series.WithTags(
			"agent_detected_language:"+langs,
			"agent_language_detection_injection_enabled:"+enabled,
		)
	)

	return []series.Series{
		series.New(languageDetectionMetricName, series.WithCount(), tags),
	}
}

// GetAgentLanguagesDetectedFromEnv gets language detection data
// that is propagated via environment variables to the injector.
//
// See: https://datadoghq.atlassian.net/browse/APMON-1364
//
// It will return nil if there were no environment variables set,
// which imply that detection itself wasn't running vs injection
// based on language detection being disabled vs no languages being
// detected.
func GetAgentLanguagesDetectedFromEnv(logger *zap.Logger) *AgentLanguagesDetected {
	return getAgentLanguagesDetected(os.LookupEnv, logger)
}

// supportedLangNames is a mapping of the names that we might get from
// language detection to their canonical "injector" name because there
// are different libraries that can produce different language names.
//
// See https://datadoghq.atlassian.net/browse/APMON-1383
var supportedLangNames = map[string]string{
	"js":     "nodejs",
	"node":   "nodejs",
	"nodejs": "nodejs",
	"php":    "php",
	"java":   "jvm",
	"jvm":    "jvm",
	"python": "python",
	"ruby":   "ruby",
	"dotnet": "dotnet",
	"go":     "go",
}

// getAgentLanguagesDetected is a dependency injectable version of [GetAgentLanguagesDetectedFromEnv].
func getAgentLanguagesDetected(lookupEnv envLookupFunc, logger *zap.Logger) *AgentLanguagesDetected {
	langsJoined, langsFound := lookupEnv(envKeyLanguagesDetected)
	injectionEnabled, injectionFound := lookupEnv(envKeyLanguageDetectionInjectionEnabled)

	if langsFound != injectionFound {
		logger.Debug("language detection environment variables did not match on being set",
			zap.Bool("langs_found", langsFound),
			zap.Bool("injection_found", injectionFound))
	}

	if !langsFound || !injectionFound {
		return nil
	}

	var enabled bool
	switch injectionEnabled {
	case "true":
		enabled = true
	case "false":
		enabled = false
	default:
		logger.Debug("language injection env var != true|false",
			zap.String("injection", injectionEnabled))
		return nil
	}

	// Validate lang names so that we don't blow up our metric tags
	// we filter in place.
	//
	// I don't know why I'm being so defensive here, but an arbitrary
	// length comma delimited string that we are going to turn
	// directly into telemetry feels unsafe.
	//
	// If it's malformed, we should probably log an error and
	// stop trying since something else is going on with the process!?
	//
	// the dd cluster-agent which is propagating the environment
	// variable here should be totally fine in terms of inputs.
	var (
		seenLangs []string
		remaining = strings.TrimSpace(langsJoined)
	)

	if remaining == "" {
		return &AgentLanguagesDetected{
			Languages: []string{"unknown"},
			Injected:  !common.FalseFlags[injectionEnabled],
		}
	}

	for {
		if len(seenLangs) > len(processor.All) {
			logger.Debug("aborting lang-detection, too many langs detected")
			return nil
		}

		if remaining == "" {
			break
		}

		l, rest, found := strings.Cut(remaining, ",")
		if val, isSupported := supportedLangNames[l]; isSupported {
			if slices.Contains(seenLangs, val) {
				logger.Debug("language is being reported twice, aborting lang-detection")
				return nil
			}
			seenLangs = append(seenLangs, val)
			remaining = rest
		} else {
			logger.Debug("found invalid string in lang-detection, aborting")
			return nil
		}

		if !found {
			break
		}
	}

	slices.Sort(seenLangs)

	return &AgentLanguagesDetected{
		Languages: seenLangs,
		Injected:  enabled,
	}
}
