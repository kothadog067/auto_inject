package preload_go

import (
	"errors"
	"fmt"
	"strings"
)

// libraryConfigField is an enumeration of all fields that we
// might want to pass from library configuration to the process
// itself.
//
// This is verbose, but we need to have a compatibility table for each
// language, and enumerating each field is the best way to do so.
type libraryConfigField int

const (
	libraryConfigFieldInvalid libraryConfigField = iota
	libraryConfigFieldTracingEnabled
	libraryConfigFieldLogInjection
	libraryConfigFieldHealthMetrics
	libraryConfigFieldRuntimeMetrics
	libraryConfigFieldTracingSamplingRate
	libraryConfigFieldTracingRateLimit
	libraryConfigFieldTracingTags
	libraryConfigFieldTracingServiceMapping
	libraryConfigFieldTracingAgentTimeout
	libraryConfigFieldTracingHeaderTags
	libraryConfigFieldTracingPartialFlushMinSpans
	libraryConfigFieldTracingDebug
	libraryConfigFieldTracingLogLevel
	libraryConfigFieldTracingMethods
	libraryConfigFieldTracingPropagationStyleInject
	libraryConfigFieldTracingPropagationStyleExtract
)

var allLibraryConfigFields = []libraryConfigField{
	libraryConfigFieldTracingEnabled,
	libraryConfigFieldLogInjection,
	libraryConfigFieldHealthMetrics,
	libraryConfigFieldRuntimeMetrics,
	libraryConfigFieldTracingSamplingRate,
	libraryConfigFieldTracingRateLimit,
	libraryConfigFieldTracingTags,
	libraryConfigFieldTracingServiceMapping,
	libraryConfigFieldTracingAgentTimeout,
	libraryConfigFieldTracingHeaderTags,
	libraryConfigFieldTracingPartialFlushMinSpans,
	libraryConfigFieldTracingDebug,
	libraryConfigFieldTracingLogLevel,
	libraryConfigFieldTracingMethods,
	libraryConfigFieldTracingPropagationStyleInject,
	libraryConfigFieldTracingPropagationStyleExtract,
}

type libraryConfigFieldValue struct {
	value     string
	shouldUse bool
}

var noopLibraryConfigValue libraryConfigFieldValue

func (field libraryConfigField) String() string {
	switch field {
	case libraryConfigFieldInvalid:
		return "invalid_placeholder_0"
	case libraryConfigFieldTracingEnabled:
		return "tracing_enabled"
	case libraryConfigFieldLogInjection:
		return "logs_injection_enabled"
	case libraryConfigFieldHealthMetrics:
		return "health_metrics_enabled"
	case libraryConfigFieldRuntimeMetrics:
		return "runtime_metrics_enabled"
	case libraryConfigFieldTracingSamplingRate:
		return "tracing_sampling_rate"
	case libraryConfigFieldTracingRateLimit:
		return "tracing_rate_limit"
	case libraryConfigFieldTracingTags:
		return "tracing_tags"
	case libraryConfigFieldTracingServiceMapping:
		return "tracing_service_mapping"
	case libraryConfigFieldTracingAgentTimeout:
		return "tracing_agent_timeout"
	case libraryConfigFieldTracingHeaderTags:
		return "tracing_header_tags"
	case libraryConfigFieldTracingPartialFlushMinSpans:
		return "tracing_partial_flush_min_spans"
	case libraryConfigFieldTracingDebug:
		return "tracing_debug"
	case libraryConfigFieldTracingLogLevel:
		return "tracing_log_level"
	case libraryConfigFieldTracingMethods:
		return "tracing_methods"
	case libraryConfigFieldTracingPropagationStyleInject:
		return "tracing_propagation_style_inject"
	case libraryConfigFieldTracingPropagationStyleExtract:
		return "tracing_propagation_style_extract"
	default:
		return fmt.Sprintf("unnamed_config_field=%d", int(field))
	}

}

var (
	ErrFieldInvalid          = errors.New("field invalid")
	ErrDefaultFieldUnhandled = errors.New("default field unhandled")
)

func (field libraryConfigField) value(c LibraryConfig) (libraryConfigFieldValue, error) {
	switch field {
	case libraryConfigFieldInvalid:
		return noopLibraryConfigValue, ErrFieldInvalid
	case libraryConfigFieldTracingEnabled:
		return scalarValue(c.Tracing), nil
	case libraryConfigFieldLogInjection:
		return scalarValue(c.LogInjection), nil
	case libraryConfigFieldHealthMetrics:
		return scalarValue(c.HealthMetrics), nil
	case libraryConfigFieldRuntimeMetrics:
		return scalarValue(c.RuntimeMetrics), nil
	case libraryConfigFieldTracingSamplingRate:
		return floatValue(c.TracingSamplingRate), nil
	case libraryConfigFieldTracingRateLimit:
		return scalarValue(c.TracingRateLimit), nil
	case libraryConfigFieldTracingTags:
		return stringSliceValue(c.TracingTags, ","), nil
	case libraryConfigFieldTracingServiceMapping:
		return mappedValue(c.TracingServiceMapping, buildTraceServiceMapping), nil
	case libraryConfigFieldTracingAgentTimeout:
		return scalarValue(c.TracingAgentTimeout), nil
	case libraryConfigFieldTracingHeaderTags:
		return mappedValue(c.TracingHeaderTags, buildTraceHeaderTags), nil
	case libraryConfigFieldTracingPartialFlushMinSpans:
		return scalarValue(c.TracingPartialFlushMinSpans), nil
	case libraryConfigFieldTracingDebug:
		return scalarValue(c.TracingDebug), nil
	case libraryConfigFieldTracingLogLevel:
		return scalarValue(c.TracingLogLevel), nil
	case libraryConfigFieldTracingMethods:
		return stringSliceValue(c.TracingMethods, ";"), nil
	case libraryConfigFieldTracingPropagationStyleInject:
		return stringSliceValue(c.TracingPropagationStyleInject, ","), nil
	case libraryConfigFieldTracingPropagationStyleExtract:
		return stringSliceValue(c.TracingPropagationStyleExtract, ","), nil
	default:
		return noopLibraryConfigValue, ErrDefaultFieldUnhandled
	}
}

func scalarValue[T int | string | bool](in *T) libraryConfigFieldValue {
	if in == nil {
		return noopLibraryConfigValue
	}

	return libraryConfigFieldValue{
		value:     fmt.Sprintf("%v", *in),
		shouldUse: true,
	}
}

func floatValue(in *float64) libraryConfigFieldValue {
	if in == nil {
		return noopLibraryConfigValue
	}

	return libraryConfigFieldValue{
		value:     fmt.Sprintf("%.2f", *in),
		shouldUse: true,
	}
}

func mappedValue[T any](v []T, transform func([]T) string) libraryConfigFieldValue {
	if len(v) == 0 {
		return noopLibraryConfigValue
	}

	return libraryConfigFieldValue{
		value:     transform(v),
		shouldUse: true,
	}
}

func stringSliceValue(in []string, sep string) libraryConfigFieldValue {
	if in == nil {
		return noopLibraryConfigValue
	}

	return libraryConfigFieldValue{
		value:     strings.Join(in, sep),
		shouldUse: true,
	}
}

func buildTraceHeaderTags(entries []TracingHeaderTagEntry) string {
	temp := make([]string, 0, len(entries))
	for _, v := range entries {
		temp = append(temp, fmt.Sprintf("%s:%s", v.Header, v.TagName))
	}
	return strings.Join(temp, ", ")
}

func buildTraceServiceMapping(entries []TracingServiceMapEntry) string {
	temp := make([]string, 0, len(entries))
	for _, v := range entries {
		temp = append(temp, fmt.Sprintf("%s:%s", v.FromKey, v.ToName))
	}
	return strings.Join(temp, ", ")
}

type libraryConfigFieldSupport struct {
	supported bool
	name      string
}

func supportedField(name string) libraryConfigFieldSupport {
	return libraryConfigFieldSupport{true, name}
}

func unsupportedField() libraryConfigFieldSupport {
	return libraryConfigFieldSupport{}
}

type LibraryConfigurationSupportFields map[libraryConfigField]libraryConfigFieldSupport

type LibraryConfigurationSupport struct {
	Fields                            LibraryConfigurationSupportFields
	UseAdditionalEnvironmentVariables bool
}

type hasLibraryConfigurationSupport interface {
	LibraryConfigurationSupport() LibraryConfigurationSupport
}

func (c LibraryConfig) Build(i hasLibraryConfigurationSupport) ([]string, error) {
	var (
		out []string
		s   = i.LibraryConfigurationSupport()
	)
	for field, support := range s.Fields {
		if !support.supported {
			continue
		}

		value, err := field.value(c)
		if err != nil {
			return nil, err
		}

		if !value.shouldUse {
			continue
		}

		out = append(out, fmt.Sprintf("%s=%s", support.name, value.value))
	}

	if s.UseAdditionalEnvironmentVariables {
		for _, v := range c.AdditionalEnvironmentVariables {
			out = append(out, fmt.Sprintf("%s=%s", v.Key, v.Value))
		}
	}

	return out, nil
}
