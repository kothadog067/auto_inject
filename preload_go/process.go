package preload_go

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"slices"
	"strings"

	"golang.org/x/exp/maps"

	"github.com/datadog/preload_go/telemetry"

	"github.com/DataDog/datadog-go/v5/statsd"
	"go.uber.org/zap"
)

type MissingLanguageError struct {
	Language string
}

func (mle MissingLanguageError) Error() string {
	return fmt.Sprintf("%s: no language support found", mle.Language)
}

type IgnoreError struct {
	Language string
}

func (ie IgnoreError) Error() string {
	return fmt.Sprintf("skipping due to ignore rules for language %s", ie.Language)
}

type LangProcessor interface {
	// LanguageSupport returns a slice of environment variables that are needed to enable language support
	LanguageSupport() (envs []string)

	// Configuration takes in the loaded [Config] and converts the configuration to the command
	// environment variables for this language
	Configuration(config Config) []string

	// Name returns the name of the processor used for telemetry, identification, etc.
	Name() string

	// Returns true if the process is a match for this language
	Match(props ConfigProps, pi ProcessInfo) bool

	// InstallationLocation returns the location where the tracer library is installed on the host file system
	InstallationLocation() string
	Version() string
	Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) bool
	GenerateDDService(args []string, envs []string) bool
}

type IgnoredArguments struct {
	Java   []string `yaml:"Java"`
	DotNet []string `yaml:"DotNet"`
	Python []string `yaml:"Python"`
	Node   []string `yaml:"Node"`
	Ruby   []string `yaml:"Ruby"`
}

type CommandLineEvaluator struct {
	Logger           *zap.Logger
	Processors       []LangProcessor
	MS               telemetry.MetricSender
	Platform         telemetry.Platform
	IgnoredArguments IgnoredArguments
}

func NewCommandLineEvaluator(logger *zap.Logger, telemetryURL string, platform telemetry.Platform, ignoredArguments IgnoredArguments) CommandLineEvaluator {

	var client telemetry.StatClient
	client, err := statsd.New("unix://"+DogstatsDSocketPath, statsd.WithMaxMessagesPerPayload(1))
	if err != nil {
		logger.Warn("customer telemetry fail", zap.Error(err))
		client = &statsd.NoOpClient{}
	}
	cle := CommandLineEvaluator{
		Logger: logger,
		Processors: []LangProcessor{
			Java{logger},
			Node{logger},
			Python{logger},
			DotNet{logger},
			Ruby{logger},
			BuildPackJava{Java{logger}},
			PythonScript{Python{logger}},
			RubyScript{Ruby{logger}},
			DotNetBinary{DotNet{logger}},
		},
		MS: telemetry.MetricSender{
			Client:        telemetry.NewClient(telemetry.ClientConfig{URL: telemetryURL, UnixDomainSocketPath: UnixDomainSocketPath}, logger),
			StatsClient:   client,
			TelemetryTags: []string{"injector_version:" + InjectorVersion},
		},
		Platform:         platform,
		IgnoredArguments: ignoredArguments,
	}
	return cle
}

type telemetryInfo struct {
	err error
	si  telemetry.ServiceInfo
	ti  telemetry.TracerInfo
}

const unknownValue = "UNKNOWN"

func (cle CommandLineEvaluator) telemetrySender(ctx context.Context, info telemetryInfo) {
	f := cle.MS.Success
	if info.err != nil {
		f = cle.MS.Failure
	}
	// make sure the required fields are populated with at least UNKNOWN
	if info.ti.Language == "" {
		info.ti.Language = unknownValue
	}
	if info.ti.TracerVersion == "" {
		info.ti.TracerVersion = unknownValue
	}
	if info.ti.LanguageVersion == "" {
		info.ti.LanguageVersion = unknownValue
	}
	if info.si.Service == "" {
		info.si.Service = unknownValue
	}
	// only report unknown language when there's a failure.
	// If there's a "success" with unknown language, don't send telemetry.
	if info.err == nil && info.ti.Language == unknownValue {
		return
	}
	err := f(ctx, cle.Platform, info.si, info.ti)
	if err != nil {
		// log telemetry errors, don't stop processes from being instrumented
		cle.Logger.Error("error sending telemetry", zap.Error(err))
	} else {
		cle.Logger.Debug("telemetry sent!", zap.Any("ServiceInfo", info.si), zap.Any("TracerInfo", info.ti))
	}
}

func matchProcessor(processors []LangProcessor, props ConfigProps, pi ProcessInfo) (LangProcessor, bool) {
	for _, p := range processors {
		if p.Match(props, pi) {
			return p, true
		}
	}
	return nil, false
}

func (cle CommandLineEvaluator) Process(ctx context.Context, props ConfigProps, pi ProcessInfo, cr ConfigReader) (_ ProcessInfoResult, err error) {
	info := telemetryInfo{
		si: telemetry.ServiceInfo{
			Service: props.ServiceProps.ConfigKey,
			Env:     props.Env,
			Version: props.Version,
		},
	}
	defer func() {
		info.err = err
		// don't send telemetry if we are ignoring the process
		if e := (IgnoreError{}); errors.As(err, &e) {
			return
		}
		cle.telemetrySender(ctx, info)
	}()
	config, err := cr.GetConfig(ctx, props)
	if err != nil {
		return ProcessInfoResult{}, fmt.Errorf("error loading config: %w", err)
	}

	// Try to detect the language based on the command line, environment and config.
	lp, ok := matchProcessor(cle.Processors, props, pi)
	if !ok {
		cle.Logger.Debug("cannot detect language")
		return ProcessInfoResult{
			ProcessInfo: pi,
			Found:       false,
		}, nil
	}

	cle.Logger.Debug(fmt.Sprintf("%v processor matched", lp.Name()))
	info.ti.Language = lp.Name()
	info.ti.TracerVersion = lp.Version()

	if !IsInstalled(lp.InstallationLocation()) {
		return ProcessInfoResult{}, MissingLanguageError{Language: lp.Name()}
	}

	// Check if the process should be ignored
	ff := pi.FindFile
	if ff == nil {
		ff = findFile
	}
	if lp.Ignore(pi.Args, pi.Envs, cle.IgnoredArguments, ff) {
		return ProcessInfoResult{}, IgnoreError{Language: info.ti.Language}
	}

	// remove the generated service name if we shouldn't generate one
	if props.ServiceNameGenerated && !lp.GenerateDDService(pi.Args, pi.Envs) {
		props.ServiceProps.DDName = ""
		props.ServiceNameGenerated = false
	}

	var additionalEnvs []string

	// Add the language support and configuration to the environment
	lsEnv := lp.LanguageSupport()
	additionalEnvs = lp.Configuration(config)
	additionalEnvs = append(additionalEnvs, lsEnv...)

	// add any found DD_ENV, DD_SERVICE, DD_VERSION
	if props.ServiceProps.DDName != "" {
		additionalEnvs = append(additionalEnvs, "DD_SERVICE="+props.ServiceProps.DDName)
	}
	if props.Env != "" {
		additionalEnvs = append(additionalEnvs, "DD_ENV="+props.Env)
	}
	if props.Version != "" {
		additionalEnvs = append(additionalEnvs, "DD_VERSION="+props.Version)
	}

	// add the DD_INJECTION_ENABLED env var
	additionalEnvs = append(additionalEnvs, BuildDDInjectionEnabled(props))

	mergedEnvs, newEnvs := cle.buildOutEnvp(pi.Envs, additionalEnvs, config.OverrideEnvVars)

	return ProcessInfoResult{
		ProcessInfo: ProcessInfo{
			FileName: pi.FileName,
			Args:     pi.Args,
			Envs:     mergedEnvs,
			NewEnvs:  newEnvs,
		},
		Found: true,
	}, nil
}

func BuildDDInjectionEnabled(props ConfigProps) string {
	// possible things that can be specified here
	// service_name
	// tracer
	// profiler (future, not implemented)
	// asm (future, not implemented)
	injected := make([]string, 0, 4)
	// can't get this far without injecting the tracer
	injected = append(injected, "tracer")
	if props.ServiceNameGenerated {
		injected = append(injected, "service_name")
	}
	return "DD_INJECTION_ENABLED=" + strings.Join(injected, ",")
}

// EnvVar is a key value pair for an environment variable
type EnvVar struct {
	Key   string `msgpack:"k"`
	Value string `msgpack:"v"`
}

func (cle CommandLineEvaluator) buildOutEnvp(exitingEnvp []string, additionalEnvs []string, overrideEnvVars bool) ([]string, []EnvVar) {
	// the default config (BASIC) does not override, the others do
	m := map[string]string{}
	initialEnvs := map[string]string{}
	var existingInjectionEnabled string
	for _, v := range exitingEnvp {
		key, value, _ := strings.Cut(v, "=")
		if key == "DD_INJECTION_ENABLED" {
			existingInjectionEnabled = value
			continue
		}
		m[key] = value
		initialEnvs[key] = value
	}
	var hasSpanTag bool
	var toolOptions string
	var nodeOptions string
	for _, v := range additionalEnvs {
		// mark spans with a tag to indicate they were injected and how they were injected
		if strings.HasPrefix(v, "DD_TAGS=") {
			v = fmt.Sprintf("%s,_dd.injection.mode:%s", v, cle.Platform)
			hasSpanTag = true
		}
		// if there was already an injection enabled var, append on the values here
		if strings.HasPrefix(v, "DD_INJECTION_ENABLED=") && existingInjectionEnabled != "" {
			_, value, _ := strings.Cut(v, "=")
			// build a set of all values, then join them together, then sort
			allVals := map[string]bool{}
			for _, val := range strings.Split(existingInjectionEnabled, ",") {
				allVals[val] = true
			}
			for _, val := range strings.Split(value, ",") {
				allVals[val] = true
			}
			allValSlice := maps.Keys(allVals)
			slices.Sort(allValSlice)
			v = fmt.Sprintf("DD_INJECTION_ENABLED=%s", strings.Join(allValSlice, ","))
		}
		if strings.HasPrefix(v, "JAVA_TOOL_OPTIONS=") {
			_, toolOptions, _ = strings.Cut(v, "=")
			continue // don't do the next part
		}
		if strings.HasPrefix(v, "NODE_OPTIONS=") {
			_, nodeOptions, _ = strings.Cut(v, "=")
			continue // don't do the next part
		}
		key, value, _ := strings.Cut(v, "=")
		if _, ok := m[key]; !ok || overrideEnvVars {
			m[key] = value
		}
	}
	if !hasSpanTag {
		m["DD_TAGS"] = fmt.Sprintf(`_dd.injection.mode:%s`, cle.Platform)
	}
	// if additionalEnvs and existingEnvp both have JAVA_TOOL_OPTIONS, merge the two
	// unless the resulting value's length is > 1024. In that case, log a warning and leave
	// the existing JAVA_TOOL_OPTIONS
	if toolOptions != "" {
		if val, ok := m["JAVA_TOOL_OPTIONS"]; ok {
			toolOptions = toolOptions + " " + val
		}
		if len(toolOptions) > 1024 {
			cle.Logger.Warn("cannot instrument -- JAVA_TOOL_OPTIONS length exceeded")
		} else {
			m["JAVA_TOOL_OPTIONS"] = toolOptions
		}
	}
	// if additionalEnvs and existingEnvp both have NODE_OPTIONS, merge the two
	if nodeOptions != "" {
		if val, ok := m["NODE_OPTIONS"]; ok {
			nodeOptions = nodeOptions + " " + val
		}
		m["NODE_OPTIONS"] = nodeOptions
	}
	outEnvp := make([]string, 0, len(m))
	updatedVars := make([]EnvVar, 0, len(m))
	for k, v := range m {
		if v != initialEnvs[k] {
			updatedVars = append(updatedVars, EnvVar{Key: k, Value: v})
		}
		outVal := k + "="
		if v != "" {
			outVal = outVal + v
		}
		outEnvp = append(outEnvp, outVal)
	}
	return outEnvp, updatedVars
}

func IsInstalled(path string) bool {
	// check to see if path exists
	// (or at least there is no error when stating it).
	if _, err := os.Stat(path); err == nil {
		return true
	}
	return false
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
// returns position, language of Process
type offsetInfo struct {
	pos      int
	language string
}

func (oi offsetInfo) String() string {
	return fmt.Sprintf(`{pos:%d, language:%q}`, oi.pos, oi.language)
}

func setFromSlice[T comparable](vals []T) map[T]bool {
	out := make(map[T]bool, len(vals))
	for _, v := range vals {
		out[v] = true
	}
	return out
}

func findOffset(args []string) offsetInfo {
	// empty slice passed in
	if len(args) == 0 {
		return offsetInfo{pos: -1}
	}
	supportedLangs := setFromSlice([]string{"java", "node", "nodemon", "python", "python3", "dotnet", "ruby", "bundle"})
	for i := 0; i < len(args); i++ {
		procName := path.Base(args[i])
		// if procName is a known language, return the pos and the language
		if supportedLangs[procName] {
			return offsetInfo{pos: i, language: procName}
		}
	}
	return offsetInfo{pos: -1}
}
