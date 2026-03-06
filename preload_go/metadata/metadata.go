package metadata

import (
	"os"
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
	// ResultClassIncompatibleRuntime indicates that injection didn't proceed because the the application runtime didn't
	// meet the language SDK requirements. Ex: Python tracer version 3.9 was injected into a python runtime version 3.7.
	ResultClassIncompatibleRuntime ResultClass = "incompatible_runtime"
	// ResultClassAlreadyInstrumented indicates that injection didn't proceed because the application is already
	// instrumented. Ex: The Java SDK was manually installed by the user, so single step aborted.
	ResultClassAlreadyInstrumented ResultClass = "already_instrumented"
	// ResultClassIncorrectInstallation indicates that there is an issue with the customers installation of Single Step.
	// Ex: Language matched to PHP but the customer doesn't have the PHP SDK installed.
	ResultClassIncorrectInstallation ResultClass = "incorrect_installation"
	// ResultClassLanguageUnknown indicates that the injector could not determine the langauge. Ex: The injector
	// successfully ran, but did not detect a supported language.
	ResultClassLanguageUnknown ResultClass = "language_unknown"
	// ResultClassInternalError indicates that something failed during injection that the user can't fix and likely
	// highlights a bug in our code. Ex: The Python tracer completes but cannot import ddtrace.
	ResultClassInternalError ResultClass = "internal_error"
	// ResultClassSuccess indicates the injection event succeeded successfully. Ex: The Javascript tracer completed
	// injection successfully.
	ResultClassSuccess ResultClass = "success"
	// ResultClassCrash indicates that the process crashed. Ex: The process crashed due to a segmentation fault.
	ResultClassCrash ResultClass = "crash"
	// ResultClassUnknown is used as a default value, but should never make it to intake. Ex: The default value for
	// result class before an appropriate class can be determined.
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
	// If there is not a pid in the message from the SDK, we should use a parent pid.
	if pid == 0 {
		pid = int32(os.Getppid())
	}
	return newMetadata(pid, componentName, componentVersion)
}

func (m *InjectionMetadata) SetResult(result Result, resultClass ResultClass, resultReason string) {
	m.Result = result
	m.ResultClass = resultClass
	m.ResultReason = resultReason
}

func (m *InjectionMetadata) SetRuntimeId(runtimeId string) {
	m.RuntimeID = runtimeId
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
