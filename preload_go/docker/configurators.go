package docker

import (
	"fmt"
	"github.com/opencontainers/runtime-spec/specs-go"
	"os"
	"strings"
)

type ConfiguratorFunc func([]string) (ConfigUpdates, error)

func (cf ConfiguratorFunc) Config(args []string) (ConfigUpdates, error) {
	return cf(args)
}

// Preload does nothing other than mount the injection volumes to let preloading work
func Preload(args []string) (ConfigUpdates, error) {
	// just add mounts
	// - /opt/datadog/inject/ld.so.preload:/etc/ld.so.preload:ro
	// - /opt/datadog:/opt/datadog:ro
	return ConfigUpdates{
		NewArgs:        args,
		AdditionalEnvs: nil,
		AdditionalMounts: []specs.Mount{
			{
				Destination: "/etc/ld.so.preload",
				Type:        "none",
				Source:      "/opt/datadog/inject/ld.so.preload",
				Options:     []string{"bind", "ro"},
			},
			{
				Destination: "/opt/datadog",
				Type:        "none",
				Source:      "/opt/datadog",
				Options:     []string{"bind", "ro"},
			},
		},
	}, nil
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

type LangProcessor func(args []string, singleString bool) ([]string, []string)

func Default(args []string) (ConfigUpdates, error) {
	fmt.Fprintf(os.Stderr, "Args passed in to Placeholder: %#v\n", args)
	oi := findOffset(args)
	if oi.pos == -1 {
		// if we don't find a known process name, mount the preload library and the tracer libraries and hope for the best.
		return ConfigUpdates{
			NewArgs: args,
			AdditionalMounts: []specs.Mount{
				{
					Destination: "/etc/ld.so.preload",
					Type:        "none",
					Source:      "/opt/datadog/inject/ld.so.preload",
					Options:     []string{"bind", "ro"},
				},
				{
					Destination: "/opt/datadog",
					Type:        "none",
					Source:      "/opt/datadog",
					Options:     []string{"bind", "ro"},
				},
			},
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
		return ConfigUpdates{}, fmt.Errorf("unknown process name %s", oi.name)
	}

	replaceArgs, additionalEnvs := lp(args[oi.pos:], oi.singleString)
	newArgs = append(args[:oi.pos], replaceArgs...)

	// if we instrument, then we don't need to mount the preload library, just the tracing libraries!
	return ConfigUpdates{
		NewArgs: newArgs,
		// eventually, we will get these env vars from config
		AdditionalEnvs: additionalEnvs,
		AdditionalMounts: []specs.Mount{
			{
				Destination: "/opt/datadog",
				Type:        "none",
				Source:      "/opt/datadog",
				Options:     []string{"bind", "ro"},
			},
		},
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

func DoNothing(args []string) (ConfigUpdates, error) {
	fmt.Fprintf(os.Stderr, "Args passed in to DoNothing: %#v\n", args)

	return ConfigUpdates{
		NewArgs:          args,
		AdditionalEnvs:   nil,
		AdditionalMounts: nil,
	}, nil
}
