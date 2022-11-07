package preload_go

import "fmt"

type DotNet struct{}

func (DotNet) LanguageSupport() ([]string, []string) {
	return nil,
		[]string{
			"DD_DOTNET_TRACER_HOME=/opt/datadog",
			"DD_TRACE_AGENT_URL=unix:///opt/datadog/inject/apm.socket",
		}
}

func (DotNet) Configuration(config Config) ([]string, []string) {
	var outArgs []string
	var outEnv []string

	if config.LogsInjection {
		outEnv = append(outEnv, "DD_LOGS_INJECTION=true")
	}
	if config.TraceSampleRate != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_TRACE_SAMPLE_RATE=%.2f", *config.TraceSampleRate))
	}

	if config.ProfilingEnabled {
		outEnv = append(outEnv, "CORECLR_ENABLE_PROFILING=1",
			"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
			"CORECLR_PROFILER_PATH=/opt/datadog/Datadog.Trace.ClrProfiler.Native.so",
		)
	}

	//TODO other fields

	return outArgs, outEnv
}

type Python struct{}

// LanguageSupport TODO
func (Python) LanguageSupport() ([]string, []string) {
	/*
	   TODO need to fork, run pip install from the local wheel and then update the command line.
	   (maybe check to see if it's already installed first before running pip install),
	*/
	return nil, nil
}

// Configuration TODO
func (Python) Configuration(config Config) ([]string, []string) {
	return nil, nil
}

type Node struct{}

func (Node) LanguageSupport() ([]string, []string) {
	return []string{
			"--require",
			"/opt/datadog/inject/node_modules/dd-trace/init",
		}, []string{
			"DD_TRACE_AGENT_URL=unix:///opt/datadog/inject/apm.socket",
		}
}

func (Node) Configuration(config Config) ([]string, []string) {
	var outArgs []string
	var outEnv []string

	if config.LogsInjection {
		outEnv = append(outEnv, "DD_LOGS_INJECTION=true")
	}
	if config.TraceSampleRate != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_TRACE_SAMPLE_RATE=%.2f", *config.TraceSampleRate))
	}

	if config.ProfilingEnabled {
		outEnv = append(outEnv, "DD_PROFILING_ENABLED=true")
	}

	//TODO other fields

	return outArgs, outEnv
}

type Java struct{}

func (Java) LanguageSupport() ([]string, []string) {
	return []string{"-javaagent:/opt/datadog/inject/dd-java-agent.jar"},
		[]string{"DD_TRACE_AGENT_URL=unix:///opt/datadog/inject/apm.socket"}
}

func (Java) Configuration(config Config) ([]string, []string) {
	var outArgs []string
	var outEnv []string

	if config.LogsInjection {
		outEnv = append(outEnv, "DD_LOGS_INJECTION=true")
	}
	if config.TraceSampleRate != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_TRACE_SAMPLE_RATE=%.2f", *config.TraceSampleRate))
	}

	if config.ProfilingEnabled {
		outArgs = append(outArgs, "-XX:FlightRecorderOptions=stackdepth=256")
		outEnv = append(outEnv, "DD_PROFILING_ENABLED=true")
	}

	//TODO other fields

	return outArgs, outEnv
}
