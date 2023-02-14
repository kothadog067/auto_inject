package preload_go

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func checkAddVal[T int | string | bool](s []string, key string, value *T) []string {
	if value != nil {
		s = append(s, fmt.Sprintf("%s=%v", key, *value))
	}
	return s
}

func checkAddFloat(s []string, key string, value *float64) []string {
	if value != nil {
		s = append(s, fmt.Sprintf("%s=%.2f", key, *value))
	}
	return s
}

func checkAddStringSlice(s []string, key string, value []string, sep string) []string {
	if value != nil {
		s = append(s, fmt.Sprintf("%s=%s", key, strings.Join(value, sep)))
	}
	return s
}

type DotNet struct{}

func (DotNet) Version() string {
	data, _ := os.ReadFile("")
	return string(data)
}

// Names returns a slice of the names of the launching process
func (DotNet) Names() []string {
	return []string{"dotnet"}
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (DotNet) InstallationLocation() string {
	return LibrariesInstallBase + "/dotnet/Datadog.Trace.ClrProfiler.Native.so"
}

func (DotNet) LanguageSupport(_ string) ([]string, []string) {
	return nil,
		[]string{
			"DD_DOTNET_TRACER_HOME=" + LibrariesInstallBase + "/dotnet",
			"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
			"CORECLR_ENABLE_PROFILING=1",
			"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
			"CORECLR_PROFILER_PATH=" + LibrariesInstallBase + "/dotnet/Datadog.Trace.ClrProfiler.Native.so",
		}
}

func (DotNet) Configuration(config Config) ([]string, []string) {
	var outArgs []string
	var outEnv []string

	outEnv = checkAddVal(outEnv, "DD_TRACE_ENABLED", config.Tracing)
	outEnv = checkAddVal(outEnv, "DD_LOGS_INJECTION", config.LogInjection)
	// config.HealthMetrics not supported in .net
	outEnv = checkAddVal(outEnv, "DD_RUNTIME_METRICS_ENABLED", config.RuntimeMetrics)

	outEnv = checkAddFloat(outEnv, "DD_TRACE_SAMPLE_RATE", config.TracingSamplingRate)
	outEnv = checkAddVal(outEnv, "DD_TRACE_RATE_LIMIT", config.TracingRateLimit)

	outEnv = checkAddStringSlice(outEnv, "DD_TAGS", config.TracingTags, ",")

	if config.TracingServiceMapping != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_TRACE_SERVICE_MAPPING=%s", buildTraceServiceMapping(config.TracingServiceMapping)))
	}

	// config.TracingAgentTimeout not supported in .net

	if config.TracingHeaderTags != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_TRACE_HEADER_TAGS=%s", buildTraceHeaderTags(config.TracingHeaderTags)))
	}

	outEnv = checkAddVal(outEnv, "DD_TRACE_PARTIAL_FLUSH_MIN_SPANS", config.TracingPartialFlushMinSpans)
	outEnv = checkAddVal(outEnv, "DD_TRACE_DEBUG", config.TracingDebug)

	// config.TracingLogLevel not supported in .net

	outEnv = checkAddStringSlice(outEnv, "DD_TRACE_METHODS", config.TracingMethods, ";")
	outEnv = checkAddStringSlice(outEnv, "DD_PROPAGATION_STYLE_INJECT", config.TracingPropagationStyleInject, ",")
	outEnv = checkAddStringSlice(outEnv, "DD_PROPAGATION_STYLE_EXTRACT", config.TracingPropagationStyleExtract, ",")

	if config.AdditionalEnvironmentVariables != nil {
		for _, v := range config.AdditionalEnvironmentVariables {
			outEnv = append(outEnv, fmt.Sprintf("%s=%s", v.Key, v.Value))
		}
	}

	return outArgs, outEnv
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

type Python struct{}

func (Python) Version() string {
	data, _ := os.ReadFile("")
	return string(data)
}

// Names returns a slice of the names of the launching process
func (Python) Names() []string {
	return []string{"python", "python3", "python2", "python3.11", "python3.10",
		"python3.9", "python3.8", "python3.7", "python3.6", "python2.7"}
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (Python) InstallationLocation() string {
	return LibrariesInstallBase + "/python"
}

// LanguageSupport runs a pip install to install the Python ddtrace library
func (Python) LanguageSupport(fileName string) ([]string, []string) {
	var outArgs []string
	outArgs = append(outArgs, "-m")
	outArgs = append(outArgs, "pip")
	outArgs = append(outArgs, "install")
	outArgs = append(outArgs, "--no-index")
	outArgs = append(outArgs, "--find-links="+LibrariesInstallBase+"/python")
	outArgs = append(outArgs, "ddtrace")
	outArgs = append(outArgs, "&&")
	outArgs = append(outArgs, "env")
	outArgs = append(outArgs, "PYTHONPATH=$("+fileName+" -c 'import ddtrace.bootstrap.sitecustomize as sc, os.path as op; print(op.abspath(op.dirname(sc.__file__)))'"+")")
	outArgs = append(outArgs, fileName)
	// --no-index prevents network usage of PyPI
	// --find-links tells PyPI to look at the given directory
	// pip will pick the matching wheel binary from the directory
	// cmd := []string{
	// 	"-m",
	// 	"pip",
	// 	"install",
	// 	"--no-index",
	// 	"--find-links", LibrariesInstallBase + "/python", "ddtrace",
	// 	"&&",
	// 	"env PYTHONPATH=$(" + fileName + "-c import ddtrace.bootstrap.sitecustomize as sc, os.path as op; print(op.abspath(op.dirname(sc.__file__))))",
	// }
	// fmt.Printf("running %v %v\n", ex, pipcmd)
	// _, err := exec.Command(ex, pipcmd...).Output()
	// if err != nil {
	// 	fmt.Printf("failed to install ddtrace\n")
	// }

	// out, err := exec.Command(ex, "-c", "import ddtrace.bootstrap.sitecustomize as sc, os.path as op; print(op.abspath(op.dirname(sc.__file__)))").Output()
	// if err != nil {
	// 	fmt.Printf("failed to get ddtrace install directory\n")
	// }
	// fmt.Printf("Got ddtrace sitecustomize %v", string(out))

	return outArgs, []string{
		"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
	}
}

func (Python) Configuration(config Config) ([]string, []string) {
	var outArgs []string
	var outEnv []string

	outEnv = checkAddVal(outEnv, "DD_TRACE_ENABLED", config.Tracing)
	outEnv = checkAddVal(outEnv, "DD_LOGS_INJECTION", config.LogInjection)
	// note: this feature is still in beta (not documented in Python)
	outEnv = checkAddVal(outEnv, "DD_RUNTIME_METRICS_ENABLED", config.RuntimeMetrics)
	outEnv = checkAddFloat(outEnv, "DD_TRACE_SAMPLE_RATE", config.TracingSamplingRate)
	outEnv = checkAddVal(outEnv, "DD_TRACE_RATE_LIMIT", config.TracingRateLimit)
	outEnv = checkAddStringSlice(outEnv, "DD_TAGS", config.TracingTags, ",")
	// note: python uses _SECONDS (contrary to other libraries)
	outEnv = checkAddVal(outEnv, "DD_TRACE_AGENT_TIMEOUT_SECONDS", config.TracingAgentTimeout)
	if config.TracingServiceMapping != nil {
		// python uses DD_SERVICE_MAPPING, not DD_TRACE_SERVICE_MAPPING
		outEnv = append(outEnv, fmt.Sprintf("DD_SERVICE_MAPPING=%s", buildTraceServiceMapping(config.TracingServiceMapping)))
	}
	if config.TracingHeaderTags != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_TRACE_HEADER_TAGS=%s", buildTraceHeaderTags(config.TracingHeaderTags)))
	}
	outEnv = checkAddVal(outEnv, "DD_TRACE_PARTIAL_FLUSH_MIN_SPANS", config.TracingPartialFlushMinSpans)
	outEnv = checkAddVal(outEnv, "DD_TRACE_DEBUG", config.TracingDebug)
	// python uses DD_TRACE_* for these
	outEnv = checkAddStringSlice(outEnv, "DD_TRACE_PROPAGATION_STYLE_INJECT", config.TracingPropagationStyleInject, ",")
	outEnv = checkAddStringSlice(outEnv, "DD_TRACE_PROPAGATION_STYLE_EXTRACT", config.TracingPropagationStyleExtract, ",")

	if config.AdditionalEnvironmentVariables != nil {
		for _, v := range config.AdditionalEnvironmentVariables {
			outEnv = append(outEnv, fmt.Sprintf("%s=%s", v.Key, v.Value))
		}
	}

	return outArgs, outEnv
}

type Node struct{}

func (Node) Version() string {
	data, _ := os.ReadFile("")
	return string(data)
}

// Names returns a slice of the names of the launching process
func (Node) Names() []string {
	return []string{"node", "nodemon"}
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (Node) InstallationLocation() string {
	return LibrariesInstallBase + "/nodejs/node_modules/dd-trace/init.js"
}

func (Node) LanguageSupport(_ string) ([]string, []string) {
	return []string{
			"--require",
			LibrariesInstallBase + "/nodejs/node_modules/dd-trace/init",
		}, []string{
			"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath,
		}
}

func (Node) Configuration(config Config) ([]string, []string) {
	var outArgs []string
	var outEnv []string

	//if config.ProfilingEnabled {
	//	outEnv = append(outEnv, "DD_PROFILING_ENABLED=true")
	//}

	outEnv = checkAddVal(outEnv, "DD_TRACING_ENABLED", config.Tracing)
	outEnv = checkAddVal(outEnv, "DD_LOGS_INJECTION", config.LogInjection)
	// config.HealthMetrics not supported in node.js
	outEnv = checkAddVal(outEnv, "DD_RUNTIME_METRICS_ENABLED", config.RuntimeMetrics)
	outEnv = checkAddFloat(outEnv, "DD_TRACE_SAMPLE_RATE", config.TracingSamplingRate)
	outEnv = checkAddVal(outEnv, "DD_TRACE_RATE_LIMIT", config.TracingRateLimit)

	outEnv = checkAddStringSlice(outEnv, "DD_TAGS", config.TracingTags, ",")

	if config.TracingServiceMapping != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_SERVICE_MAPPING=%s", buildTraceServiceMapping(config.TracingServiceMapping)))
	}

	// config.TracingAgentTimeout not supported in node.js
	// config.TracingHeaderTags not supported in node.js

	outEnv = checkAddVal(outEnv, "DD_TRACE_PARTIAL_FLUSH_MIN_SPANS", config.TracingPartialFlushMinSpans)
	outEnv = checkAddVal(outEnv, "DD_TRACE_DEBUG", config.TracingDebug)
	outEnv = checkAddVal(outEnv, "DD_TRACE_LOG_LEVEL", config.TracingLogLevel)

	// config.TracingMethods not supported in node.js
	// config.TracingPropagationStyleInject not supported in node.js
	// config.TracingPropagationStyleExtract not supported in node.js

	if config.AdditionalEnvironmentVariables != nil {
		for _, v := range config.AdditionalEnvironmentVariables {
			outEnv = append(outEnv, fmt.Sprintf("%s=%s", v.Key, v.Value))
		}
	}

	return outArgs, outEnv
}

var ErrSkipInjection = errors.New("skip injection -- unable to adjust offset")

type NPM struct {
	Node
}

// Names returns a slice of the names of the launching process
func (NPM) Names() []string {
	return []string{"npm"}
}

func (NPM) Adjust(args []string) (int, error) {
	if len(args) < 2 {
		return 0, ErrSkipInjection
	}
	switch args[1] {
	case "start":
		return 1, nil
	case "run":
		if len(args) < 3 {
			return 0, ErrSkipInjection
		}
		return 2, nil
	}
	return 0, ErrSkipInjection
}

type Java struct{}

func (Java) Version() string {
	data, _ := os.ReadFile("")
	return string(data)
}

// Names returns a slice of the names of the launching process
func (Java) Names() []string {
	return []string{"java"}
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (Java) InstallationLocation() string {
	return LibrariesInstallBase + "/java/dd-java-agent.jar"
}

func (Java) LanguageSupport(_ string) ([]string, []string) {
	return []string{"-javaagent:" + LibrariesInstallBase + "/java/dd-java-agent.jar"},
		[]string{"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath}
}

func (Java) Configuration(config Config) ([]string, []string) {
	var outArgs []string
	var outEnv []string

	//if config.ProfilingEnabled {
	//	outArgs = append(outArgs, "-XX:FlightRecorderOptions=stackdepth=256")
	//	outEnv = append(outEnv, "DD_PROFILING_ENABLED=true")
	//}

	outEnv = checkAddVal(outEnv, "DD_TRACE_ENABLED", config.Tracing)
	outEnv = checkAddVal(outEnv, "DD_LOGS_INJECTION", config.LogInjection)
	outEnv = checkAddVal(outEnv, "DD_TRACE_HEALTH_METRICS_ENABLED", config.HealthMetrics)
	// config.RuntimeMetrics not supported in Java

	outEnv = checkAddFloat(outEnv, "DD_TRACE_SAMPLE_RATE", config.TracingSamplingRate)

	// config.TracingRateLimit not supported in Java

	outEnv = checkAddStringSlice(outEnv, "DD_TAGS", config.TracingTags, ",")

	if config.TracingServiceMapping != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_SERVICE_MAPPING=%s", buildTraceServiceMapping(config.TracingServiceMapping)))
	}

	outEnv = checkAddVal(outEnv, "DD_TRACE_AGENT_TIMEOUT", config.TracingAgentTimeout)

	if config.TracingHeaderTags != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_TRACE_HEADER_TAGS=%s", buildTraceHeaderTags(config.TracingHeaderTags)))
	}

	outEnv = checkAddVal(outEnv, "DD_TRACE_PARTIAL_FLUSH_MIN_SPANS", config.TracingPartialFlushMinSpans)

	// config.TracingDebug not supported in Java

	outEnv = checkAddStringSlice(outEnv, "DD_TRACE_METHODS", config.TracingMethods, ";")

	// config.TracingPropagationStyleInject not supported in Java
	// config.TracingPropagationStyleExtract not supported in Java

	if config.AdditionalEnvironmentVariables != nil {
		for _, v := range config.AdditionalEnvironmentVariables {
			outEnv = append(outEnv, fmt.Sprintf("%s=%s", v.Key, v.Value))
		}
	}

	return outArgs, outEnv
}

type MVN struct {
	Java
}

// Names returns a slice of the names of the launching process
func (MVN) Names() []string {
	return []string{"mvn"}
}

func (MVN) Adjust(args []string) (int, error) {
	if len(args) < 2 {
		return 0, ErrSkipInjection
	}
	switch args[1] {
	case "spring-boot:run":
		return 1, nil
	}
	return 0, ErrSkipInjection
}

func (MVN) LanguageSupport(_ string) ([]string, []string) {
	return []string{`-Dspring-boot.run.jvmArguments="-javaagent:" + LibrariesInstallBase + "/java/dd-java-agent.jar"`},
		[]string{"DD_TRACE_AGENT_URL=unix://" + UnixDomainSocketPath}
}
