package preload_go

import (
	"context"
	"fmt"
	"strings"

	"go.uber.org/zap"
)

type LangProcessor interface {
	// LanguageSupport returns a slice of command line arguments and a slice of environment variables
	// that are needed to enable language support
	LanguageSupport() (args []string, envs []string)

	// Configuration takes in the loaded [Config] and converts the configuration to the command
	// line arguments and environment variables for this language
	Configuration(config Config) ([]string, []string)
}

type Adjuster interface {
	Adjust(args []string) (int, error)
}

func Process(ctx context.Context, env, service string, pi ProcessInfo, cr ConfigReader, logger *zap.Logger) (ProcessInfoResult, error) {
	config, err := cr.GetConfig(ctx, env, service)
	if err != nil {
		return ProcessInfoResult{}, fmt.Errorf("error loading config: %w", err)
	}

	oi := findOffset(pi.Args)
	logger.Debug("offset info found", zap.Any("oi", oi))

	var lp LangProcessor
	langName := config.ServiceLanguage
	if oi.name != "" && oi.name != langName {
		logger.Debug("overriding config language",
			zap.String("config_val", config.ServiceLanguage),
			zap.String("found_val", oi.name))
		langName = oi.name
	}
	// if we can't figure out a language, we can't Process, so let's just return without an error, but
	// with found set to false
	if langName == "" {
		logger.Debug("cannot detect language")
		return ProcessInfoResult{
			ProcessInfo: pi,
			Found:       false,
		}, nil
	}
	switch langName {
	case "java":
		lp = Java{}
	case "node", "nodemon":
		lp = Node{}
	case "python", "python3":
		lp = Python{}
	case "dotnet":
		lp = DotNet{}
	case "npm":
		lp = NPM{}
	default:
		return ProcessInfoResult{}, fmt.Errorf("unknown language %s", langName)
	}

	var newArgs []string
	var additionalEnvs []string
	if oi.pos == -1 {
		// if this happens, we can set environment variables (based on the value set for the language property of the config),
		// but we can't fix the command line. This allows us to support .NET processes that aren't started with the
		// .net launcher and Go/C++ processes that are instrumented manually, but need to be configured.
		_, lsEnv := lp.LanguageSupport()
		_, additionalEnvs = lp.Configuration(config)
		additionalEnvs = append(additionalEnvs, lsEnv...)
		newArgs = pi.Args
	} else {
		var replaceArgs []string
		replaceArgs, additionalEnvs, err = buildArgsAndEnv(pi.Args[oi.pos:], oi.singleString, config, lp)
		if err != nil {
			return ProcessInfoResult{
				ProcessInfo: pi,
				Found:       false,
			}, err
		}
		newArgs = append(pi.Args[:oi.pos], replaceArgs...)
	}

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

func buildArgsAndEnv(args []string, singleString bool, config Config, lp LangProcessor) ([]string, []string, error) {
	var outEnv []string
	var newArgs []string

	lsArgs, lsEnv := lp.LanguageSupport()
	configArgs, configEnv := lp.Configuration(config)

	outEnv = append(outEnv, lsEnv...)
	outEnv = append(outEnv, configEnv...)

	newArgs = append(newArgs, lsArgs...)
	newArgs = append(newArgs, configArgs...)

	var outArgs []string
	var inArgs []string
	reMerge := false
	if singleString {
		reMerge = true
		// args should only be length 1
		inArgs = strings.Split(args[0], " ")
	} else {
		inArgs = args
	}
	additionalOffset := 0
	if doAdjust, ok := lp.(Adjuster); ok {
		var err error
		additionalOffset, err = doAdjust.Adjust(inArgs)
		if err != nil {
			return nil, nil, err
		}
	}
	outArgs = make([]string, 0, len(inArgs)+len(newArgs))
	outArgs = append(outArgs, inArgs[:additionalOffset+1]...)
	outArgs = append(outArgs, newArgs...)
	outArgs = append(outArgs, inArgs[additionalOffset+1:]...)
	if reMerge {
		outString := strings.Join(outArgs, " ")
		outArgs = []string{outString}
	}

	if reMerge {
		outString := strings.Join(outArgs, " ")
		outArgs = []string{outString}
	}

	return outArgs, outEnv, nil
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
// returns position, name of Process, and a bool (true == make into a single string)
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
			// get just the first part, in case we're in a sh -c multipart string
			procName, _, _ := strings.Cut(v, " ")
			// now get just the Process name, in case the whole path was specified
			procParts := strings.Split(procName, "/")
			procName = procParts[len(procParts)-1]

			switch procName {
			case "java", "node", "nodemon", "python", "python3", "dotnet", "npm":
				return offsetInfo{pos: i, name: procName, singleString: singleString}
			}
		}
	}
	return offsetInfo{pos: -1}
}
