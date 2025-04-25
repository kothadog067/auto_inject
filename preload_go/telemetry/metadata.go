package telemetry

import (
	"os"

	"github.com/shirou/gopsutil/v4/process"
)

const (
	// InjectorName is the component name of the injector itself.
	InjectorName = "injector"
)

// Result is the result of the injection. It can be set by the injector or the tracers.
type Result string

const (
	// ResultSuccess is the result of a successful injection.
	ResultSuccess Result = "success"
	// ResultSkipped is the result of a skipped injection. This indicates that we did not inject the tracer into the
	// process due to incompatibility.
	ResultSkipped Result = "skipped"
	// ResultFailed is the result of a failed injection. This indicates that we attempted to inject the tracer into the
	// process but failed even though the process was compatible with injection.
	ResultFailed Result = "failed"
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
)

// ComponentType is the type of the component that performed the injection. It can be set by the injector, tracers, or
// even the agent.
type ComponentType string

const (
	// ComponentTypeTracer represents a language SDK tracer (e.g., python, ruby, etc.).
	ComponentTypeTracer ComponentType = "tracer"
	// ComponentTypeInjector represents the injector itself.
	ComponentTypeInjector ComponentType = "injector"
	// ComponentTypeInstaller represents a component that sets up the injector (e.g., cluster-agent).
	ComponentTypeInstaller ComponentType = "installer"
)

// InjectionMetadata is used to collect metadata about the results of the injection. It's sent both from the injector
// and the tracer through instrumentation telemetry.
type InjectionMetadata struct {
	// Component is the name of the component that performed the injection (e.g., "python").
	Component string `json:"component"`
	// ComponentVersion is the version of the component (e.g., "3.5.1").
	ComponentVersion string `json:"component_version"`
	// ComponentType is the type of the component (e.g., "tracer").
	ComponentType ComponentType `json:"component_type"`
	// Result is the result of the injection (e.g., "skipped").
	Result Result `json:"result"`
	// ResultReason is a customer facing reason for the injection result (e.g., "the ddtrace package was already present").
	ResultReason string `json:"result_reason"`
	// ResultClass is a general class of the result (e.g., "already_instrumented").
	ResultClass ResultClass `json:"result_type"`
	// ProcessID is the process ID of the process that was injected (e.g., 40982).
	ProcessID int32 `json:"process_id"`
	// ProcessCreateTime is the time the process was started (e.g., 1745605667548).
	ProcessCreateTime int64 `json:"process_create_time"`
}

// NewInjectorMetadata creates a new InjectionMetadata instance for the injector to use internally.
func NewInjectorMetadata(result Result, resultClass ResultClass, reason string) *InjectionMetadata {
	pid := int32(os.Getpid())
	proc := &process.Process{
		Pid: pid,
	}
	createTime, _ := proc.CreateTime()
	return &InjectionMetadata{
		Component:         InjectorName,
		ComponentVersion:  InjectorVersion,
		ComponentType:     ComponentTypeInjector,
		Result:            result,
		ResultReason:      reason,
		ResultClass:       resultClass,
		ProcessID:         pid,
		ProcessCreateTime: createTime,
	}
}

// NewTracerMetadata creates a new InjectionMetadata instance to use for telemetry forwarding from the tracer.
func NewTracerMetadata(pid int32) *InjectionMetadata {
	proc := &process.Process{
		Pid: pid,
	}
	createTime, _ := proc.CreateTime()
	return &InjectionMetadata{
		ComponentType:     ComponentTypeTracer,
		ProcessID:         pid,
		ProcessCreateTime: createTime,
	}
}

// WithComponent sets the component type of the metadata.
func (m *InjectionMetadata) WithComponent(component string) *InjectionMetadata {
	m.Component = component
	return m
}

// WithComponentVersion sets the component version of the metadata.
func (m *InjectionMetadata) WithComponentVersion(version string) *InjectionMetadata {
	m.ComponentVersion = version
	return m
}

// WithResult sets the result of the metadata.
func (m *InjectionMetadata) WithResult(result string) *InjectionMetadata {
	m.Result = Result(result)
	return m
}

// WithResultReason sets the result reason of the metadata.
func (m *InjectionMetadata) WithResultReason(reason string) *InjectionMetadata {
	m.ResultReason = reason
	return m
}

// WithResultClass sets the result class of the metadata.
func (m *InjectionMetadata) WithResultClass(resultClass string) *InjectionMetadata {
	m.ResultClass = ResultClass(resultClass)
	return m
}
