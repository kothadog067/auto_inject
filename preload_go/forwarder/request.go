package forwarder

import (
	"strings"

	"github.com/datadog/preload_go/metadata"
)

const (
	UnknownValue        = "unknown"
	SuccessMetricPrefix = "library_entrypoint.complete"
	ErrorMetricPrefix   = "library_entrypoint.error"
	AbortMetricPrefix   = "library_entrypoint.abort"
)

type LibraryEntryPointTelemetry struct {
	Metadata PayloadMetadata `json:"metadata"`
	Points   []PayloadPoints `json:"points"`
}

type PayloadMetadata struct {
	LanguageName    string               `json:"language_name"`
	LanguageVersion string               `json:"language_version"`
	RuntimeName     string               `json:"runtime_name"`
	RuntimeVersion  string               `json:"runtime_version"`
	TracerName      string               `json:"tracer_name"`
	TracerVersion   string               `json:"tracer_version"`
	Pid             int                  `json:"pid"`
	Result          metadata.Result      `json:"result"`
	ResultClass     metadata.ResultClass `json:"result_class"`
	ResultReason    string               `json:"result_reason"`
}

type PayloadPoints struct {
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}

func (payload *LibraryEntryPointTelemetry) Enrich() {
	// Update the metadata with unknown values if they are not set.
	if payload.Metadata.LanguageName == "" {
		payload.Metadata.LanguageName = UnknownValue
	}
	if payload.Metadata.LanguageVersion == "" {
		payload.Metadata.LanguageVersion = UnknownValue
	}
	if payload.Metadata.RuntimeName == "" {
		payload.Metadata.RuntimeName = UnknownValue
	}
	if payload.Metadata.RuntimeVersion == "" {
		payload.Metadata.RuntimeVersion = UnknownValue
	}
	if payload.Metadata.TracerVersion == "" {
		payload.Metadata.TracerVersion = UnknownValue
	}

	// If the tracer name is not set, we assume it is the same as the language name.
	if payload.Metadata.TracerName == "" {
		payload.Metadata.TracerName = payload.Metadata.LanguageName
	}

	payload.encrichResult()

}

func (payload *LibraryEntryPointTelemetry) encrichResult() {
	// If the result is already set, we should assume that the tracer has already determined the result, class, and
	// reason.
	if payload.Metadata.Result != "" {
		return
	}

	// Otherwise, attempt to determine the result, class, and reason from the metrics.
	for _, point := range payload.Points {
		if strings.HasPrefix(point.Name, SuccessMetricPrefix) {
			payload.Metadata.Result = metadata.ResultSuccess
			payload.Metadata.ResultClass = metadata.ResultClassSuccess
			payload.Metadata.ResultReason = "the tracer was successfully injected"
			return
		}

		if strings.HasPrefix(point.Name, ErrorMetricPrefix) {
			payload.Metadata.Result = metadata.ResultError
			rawReason := reasonFromTags(metadata.ResultError, point.Tags)
			payload.Metadata.ResultClass = formatResultClass(rawReason)
			payload.Metadata.ResultReason = formatReason(rawReason)
			return
		}

		if strings.HasPrefix(point.Name, AbortMetricPrefix) {
			payload.Metadata.Result = metadata.ResultAbort
			rawReason := reasonFromTags(metadata.ResultAbort, point.Tags)
			payload.Metadata.ResultClass = formatResultClass(rawReason)
			payload.Metadata.ResultReason = formatReason(rawReason)
			return
		}
	}

	// Set unknown if we can't determine it from metrics.
	payload.Metadata.Result = metadata.ResultUnknown
	payload.Metadata.ResultClass = metadata.ResultClassLanguageUnknown
	payload.Metadata.ResultReason = "the forwarder was not provided with a result and was unable to determine the result from metrics"
}

func reasonFromTags(result metadata.Result, tags []string) string {
	for _, tag := range tags {
		switch result {
		case metadata.ResultError:
			if strings.HasPrefix(tag, "error_type:") {
				return strings.TrimPrefix(tag, "error_type:")
			}
		case metadata.ResultAbort:
			if strings.HasPrefix(tag, "reason:") {
				return strings.TrimPrefix(tag, "reason:")
			}
		}
	}
	return UnknownValue
}

func formatResultClass(reason string) metadata.ResultClass {
	return metadata.ResultClass(strings.ReplaceAll(strings.ToLower(reason), " ", "_"))
}

func formatReason(reason string) string {
	return strings.ReplaceAll(reason, "_", " ")
}
