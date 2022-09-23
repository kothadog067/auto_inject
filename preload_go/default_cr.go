package main

import (
	"fmt"
	"strings"
)

type LangProcessor func(args []string, singleString bool) ([]string, []string)

type DefaultConfigReader struct{}

func (dcr DefaultConfigReader) GetConfig(name string, pi ProcessInfo) (ProcessInfoResult, error) {
	oi := findOffset(pi.Args)
	if oi.pos == -1 {
		return ProcessInfoResult{
			ProcessInfo: pi,
			Found:       false,
		}, nil
	}

	var newArgs []string
	var lp LangProcessor
	switch oi.name {
	case "java":
		lp = addJava
	case "node", "nodemon":
		lp = addNode
	case "python", "python3":
		lp = addPython
	case "dotnet":
		lp = addDotNet
	default:
		return ProcessInfoResult{}, fmt.Errorf("unknown process name %s", oi.name)
	}

	replaceArgs, additionalEnvs := lp(pi.Args[oi.pos:], oi.singleString)
	newArgs = append(pi.Args[:oi.pos], replaceArgs...)

	// override existing envvars with new ones
	m := map[string]bool{}
	for _, v := range pi.Envs {
		m[v] = true
	}
	for _, v := range additionalEnvs {
		m[v] = true
	}
	outEnvp := make([]string, 0, len(m))
	for k := range m {
		outEnvp = append(outEnvp, k)
	}

	return ProcessInfoResult{
		ProcessInfo: ProcessInfo{
			Args:     newArgs,
			Envs:     outEnvp,
			FileName: pi.FileName,
		},
		Found: true,
	}, nil
}

func addDotNet(args []string, singleString bool) ([]string, []string) {
	return args, []string{
		"CORECLR_ENABLE_PROFILING=1",
		"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
		"CORECLR_PROFILER_PATH=/opt/datadog/Datadog.Trace.ClrProfiler.Native.so",
		"DD_DOTNET_TRACER_HOME=/opt/datadog",
		"DD_TRACE_AGENT_URL=unix:///opt/datadog/inject/apm.socket",
		"DD_TRACE_SAMPLE_RATE=1",
	}
}

func addPython(args []string, singleString bool) ([]string, []string) {
	return args, nil
}

func addNode(args []string, singleString bool) ([]string, []string) {
	var outArgs []string
	if singleString {
		// args should only be length 1, want to insert the additional parameters after the first space
		startString := args[0]
		proc, rest, _ := strings.Cut(startString, " ")
		endString := strings.Join([]string{proc, "--require", "/opt/datadog/inject/node_modules/dd-trace/init", rest}, " ")
		outArgs = []string{endString}
	} else {
		outArgs = make([]string, 0, len(args)+2)
		outArgs = append(outArgs, args[0])
		outArgs = append(outArgs, "--require", "/opt/datadog/inject/node_modules/dd-trace/init")
		outArgs = append(outArgs, args[1:]...)
	}
	return outArgs, []string{
		"DD_TRACE_AGENT_URL=unix:/opt/datadog/inject/apm.socket",
		"DD_LOGS_INJECTION=true",
		"DD_TRACE_SAMPLE_RATE=1",
		"DD_PROFILING_ENABLED=true",
	}
}

func addJava(args []string, singleString bool) ([]string, []string) {
	var outArgs []string
	if singleString {
		// args should only be length 1, want to insert the additional parameters after the first space
		startString := args[0]
		proc, rest, _ := strings.Cut(startString, " ")
		endString := strings.Join([]string{proc, "-javaagent:/opt/datadog/inject/dd-java-agent.jar", "-XX:FlightRecorderOptions=stackdepth=256", rest}, " ")
		outArgs = []string{endString}
	} else {
		outArgs = make([]string, 0, len(args)+2)
		outArgs = append(outArgs, args[0])
		outArgs = append(outArgs, "-javaagent:/opt/datadog/inject/dd-java-agent.jar", "-XX:FlightRecorderOptions=stackdepth=256")
		outArgs = append(outArgs, args[1:]...)
	}
	return outArgs, []string{
		"DD_TRACE_AGENT_URL=unix:///opt/datadog/inject/apm.socket",
		"DD_LOGS_INJECTION=true",
		"DD_TRACE_SAMPLE_RATE=1",
		"DD_PROFILING_ENABLED=true",
	}
}

/*
With ENTRYPOINT UNSET
With CMD SET TO: CMD [ "nodemon","index.js" ]
node        | Args passed in to DoNothing: []string{"docker-entrypoint.sh", "nodemon", "index.js"}

With ENTRYPOINT UNSET
With CMD SET TO: CMD nodemon index.js
node        | Args passed in to DoNothing: []string{"docker-entrypoint.sh", "/bin/sh", "-c", "nodemon index.js"}

With ENTRYPOINT SET TO: ENTRYPOINT ["/usr/bin/dumb-init", "--"]
With CMD SET TO: CMD nodemon index.js
node        | Args passed in to DoNothing: []string{"/usr/bin/dumb-init", "--", "/bin/sh", "-c", "nodemon index.js"}

With ENTRYPOINT SET TO: ENTRYPOINT ["/usr/bin/dumb-init", "--"]
With CMD SET TO: CMD [ "nodemon","index.js" ]
node        | Args passed in to DoNothing: []string{"/usr/bin/dumb-init", "--", "nodemon", "index.js"}


With docker-compose command set to:
    command: /home/apache-tomcat-9.0.63/bin/catalina.sh run
No CMD or ENTRYPOINT set

tomcat      | Args passed in to DoNothing: []string{"/home/apache-tomcat-9.0.63/bin/catalina.sh", "run"}
(fall back to preload lib in this case...)

With docker run --init:
Args passed in to DoNothing: []string{"/sbin/docker-init", "--", "docker-entrypoint.sh", "nodemon", "index.js"}

*/

// need cases for different structures of Args
/*
	cases for first param:
	- dumb-init
	- tini
	- sh
	- bash
	- env
	- java
	- dotnet
	- python/python3
	- node/nodemon
*/
// returns position, name of process, and a bool (true == make into a single string)
type offsetInfo struct {
	pos          int
	name         string
	singleString bool
}

func findOffset(args []string) offsetInfo {
	skipUntil := ""
	singleString := false
	for i, v := range args {
		if skipUntil != "" {
			if v == skipUntil {
				skipUntil = ""
			}
			continue
		}
		procParts := strings.Split(v, "/")
		procName := procParts[len(procParts)-1]
		switch procName {
		case "dumb-init", "docker-init", "tini":
			skipUntil = "--"
		case "sh", "bash":
			skipUntil = "-c"
			singleString = true
		default:
			// get just the first part, in case we're in a sh -c multi-part string
			procName, _, _ := strings.Cut(v, " ")
			// now get just the process name, in case the whole path was specified
			procParts := strings.Split(procName, "/")
			procName = procParts[len(procParts)-1]

			switch procName {
			case "java", "node", "nodemon", "python", "python3", "dotnet":
				return offsetInfo{pos: i, name: procName, singleString: singleString}
			}
		}
	}
	return offsetInfo{pos: -1}
}
