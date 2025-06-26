package metadata

import (
	"time"

	"github.com/google/uuid"

	"github.com/datadog/preload_go/memfd"
	"github.com/datadog/preload_go/process"
	"github.com/datadog/preload_go/version"
)

const (
	// UnknownValue is used to indicate that a value is unknown or not set.
	UnknownValue = "unknown"
)

// Result is the result of the injection. It can be set by the injector or the tracers.
type Result string

const (
	// ResultSuccess is the result of a successful injection.
	ResultSuccess Result = "success"
	// ResultAbort is the result of a skipped injection. This indicates that we did not inject the tracer into the
	// process due to incompatibility.
	ResultAbort Result = "abort"
	// ResultError is the result of a failed injection. This indicates that we attempted to inject the tracer into the
	// process but failed even though the process was compatible with injection.
	ResultError Result = "error"
	// ResultUnknown should only ever be used when we can't determine the result from metrics for an old tracer.
	ResultUnknown Result = "unknown"
)

// ResultClass is a general class of the result. It can be set by the injector or the tracers.
// It is used to group similar results together at a high level.
type ResultClass string

const (
	// ResultClassAlreadyInstrumented indicates that the process was already instrumented with a tracer and we did not
	// inject a duplicate.
	ResultClassAlreadyInstrumented ResultClass = "already_instrumented"
	// ResultClassIncompatible indicates that we could not detect a supported language in the process.
	ResultClassLanguageUnknown ResultClass = "language_unknown"
	// ResultClassIncompatibleRuntime indicates that the process was not compatible with the tracer.
	ResultClassIncompatibleRuntime ResultClass = "incompatible_runtime"
	// ResultClassMissingDependency indicates that the process was compatible with the tracer but we could not inject
	// the tracer due to a missing dependency (e.g., the ddtrace package was not present).
	ResultClassMissingDependency ResultClass = "missing_dependency"
	// ResultClassSuccess indicates that the process was successfully instrumented with the tracer.
	ResultClassSuccess ResultClass = "success"
	// ResultClassUnknown indicates that the result class is unknown. This should only be used when we can't determine the
	// result class from the metrics for an old tracer.
	ResultClassUnknown ResultClass = "unknown"
)

// InjectionMetadata is used to collect metadata about the results of the injection. It's sent both from the injector
// and the tracer through instrumentation telemetry.
type InjectionMetadata struct {
	// Component is the name of the component that performed the injection (e.g., "python").
	Component string `json:"component"`
	// ComponentVersion is the version of the component (e.g., "3.5.1").
	ComponentVersion string `json:"component_version"`
	// Result is the result of the injection (e.g., "skipped").
	Result Result `json:"result"`
	// ResultReason is a customer facing reason for the injection result (e.g., "the ddtrace package was already present").
	ResultReason string `json:"result_reason"`
	// ResultClass is a general class of the result (e.g., "already_instrumented").
	ResultClass ResultClass `json:"result_class"`
	// RuntimeID is the runtime ID of the process that was injected (e.g., "f81d4fae-7dec-11d0-a765-00a0c91e6bf6").
	RuntimeID string `json:"runtime_id"`
	// CommandLine is the command line of the process that was injected (e.g., "/usr/bin/python3 app.py --port 8080").
	CommandLine string `json:"command_line"`
	// TimestampMillis is the timestamp of the injection in milliseconds since epoch (e.g., 1746722642).
	TimestampMillis int64 `json:"timestamp_millis"`
	// CreateTimeMillis is the time when the process was created in milliseconds since epoch (e.g., 1746722642).
	CreateTimeMillis int64 `json:"create_time_millis"`
	// Language is the language of the process that was injected (e.g., "python").
	Language string `json:"language"`
}

func NewInjectionMetadata(pid int32) *InjectionMetadata {
	return newMetadata(pid, version.InjectorName, version.InjectorVersion)
}

func NewForwarderMetadata(pid int32, componentName string, componentVersion string) *InjectionMetadata {
	return newMetadata(pid, componentName, componentVersion)
}

func (m *InjectionMetadata) SetResult(result Result, resultClass ResultClass, resultReason string) {
	m.Result = result
	m.ResultClass = resultClass
	m.ResultReason = resultReason
}

func newMetadata(pid int32, componentName string, componentVersion string) *InjectionMetadata {
	memfdInfo, err := memfd.GetMemfdInfo(pid)
	if err != nil {
		memfdInfo = &memfd.MemfdInfo{
			RuntimeID: uuid.New().String(),
		}
	}

	processInfo, err := process.NewProcessInfo(pid)
	if err != nil {
		processInfo = &process.ProcessInfo{
			Pid:              pid,
			CommandLine:      UnknownValue,
			CreateTimeMillis: 0,
		}
	}

	return &InjectionMetadata{
		Component:        componentName,
		ComponentVersion: componentVersion,
		RuntimeID:        memfdInfo.RuntimeID,
		CommandLine:      processInfo.CommandLine,
		TimestampMillis:  time.Now().UnixMilli(),
		CreateTimeMillis: processInfo.CreateTimeMillis,
		Language:         memfdInfo.LanguageName,
	}
}
