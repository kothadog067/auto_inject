package preload_go

import (
	"bytes"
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
	// LanguageSupport returns a slice of command line arguments and a slice of environment variables
	// that are needed to enable language support
	LanguageSupport() (args []string, envs []string)

	// Configuration takes in the loaded [Config] and converts the configuration to the command
	// line arguments and environment variables for this language
	Configuration(config Config) ([]string, []string)

	// Names returns a slice of the names of the launching process
	Names() []string

	// InstallationLocation returns the location where the tracer library is installed on the host file system
	InstallationLocation() string
	Version() string
	Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) bool
	GenerateDDService(args []string, envs []string) bool
}

type ExtendedProcessor interface {
	LangProcessor
	Match(props ConfigProps, pi ProcessInfo) bool
}

type Adjuster interface {
	Adjust(args []string) (int, error)
}

type IgnoredArguments struct {
	Java   []string `yaml:"Java"`
	DotNet []string `yaml:"DotNet"`
	Python []string `yaml:"Python"`
	Node   []string `yaml:"Node"`
	Ruby   []string `yaml:"Ruby"`
}

type CommandLineEvaluator struct {
	Logger    *zap.Logger
	Languages map[string]LangProcessor
	// InstallationLocations is used to check in the file system to see if a tracer is installed.
	// Use this instead of directly calling LangProcessor.InstallationLocation so that it can
	// be overriden for tests
	InstallationLocations map[string]string
	MS                    telemetry.MetricSender
	Platform              telemetry.Platform
	Alternatives          []ExtendedProcessor
	IgnoredArguments      IgnoredArguments
}

func NewCommandLineEvaluator(logger *zap.Logger, telemetryURL string, platform telemetry.Platform, ignoredArguments IgnoredArguments) CommandLineEvaluator {

	var client telemetry.StatClient
	client, err := statsd.New("unix://"+DogstatsDSocketPath, statsd.WithMaxMessagesPerPayload(1))
	if err != nil {
		logger.Warn("customer telemetry fail", zap.Error(err))
		client = &statsd.NoOpClient{}
	}
	cle := CommandLineEvaluator{
		Logger:                logger,
		Languages:             map[string]LangProcessor{},
		InstallationLocations: map[string]string{},
		MS: telemetry.MetricSender{
			Client:      telemetry.NewClient(telemetry.ClientConfig{URL: telemetryURL, UnixDomainSocketPath: UnixDomainSocketPath}, logger),
			StatsClient: client,
		},
		Platform:         platform,
		IgnoredArguments: ignoredArguments,
	}
	for _, lp := range []LangProcessor{Java{}, Node{logger}, Python{}, DotNet{}, MVN{}, Ruby{}} {
		for _, name := range lp.Names() {
			cle.Languages[name] = lp
			cle.InstallationLocations[name] = lp.InstallationLocation()
		}
	}
	cle.Alternatives = []ExtendedProcessor{BuildPackJava{}, PythonScript{}, RubyScript{}, DotNetBinary{}}
	for _, lp := range cle.Alternatives {
		for _, name := range lp.Names() {
			cle.Languages[name] = lp
			cle.InstallationLocations[name] = lp.InstallationLocation()
		}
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

func (cle CommandLineEvaluator) findLangAndOffset(configLanguage string, props ConfigProps, pi ProcessInfo) offsetInfo {
	offsetInfo := findOffset(pi.Args)
	cle.Logger.Debug("offset info found", zap.Any("offsetInfo", offsetInfo))

	if offsetInfo.language == "" && configLanguage != "" {
		cle.Logger.Debug("no language found, using config language",
			zap.String("config_val", configLanguage))
		offsetInfo.language = configLanguage
	} else if offsetInfo.language != "" && configLanguage != "" {
		// log that what was specified in the config didn't match what was found
		cle.Logger.Debug("overriding config language",
			zap.String("config_val", configLanguage),
			zap.String("found_val", offsetInfo.language))
	}

	// if we can't figure out a language from the command line, try alternate methods
	if offsetInfo.language == "" {
		cle.Logger.Debug("trying alternate methods")
		for _, alternate := range cle.Alternatives {
			if alternate.Match(props, pi) {
				cle.Logger.Debug(fmt.Sprintf("%T matched", alternate))
				offsetInfo.language = alternate.Names()[0]
				break
			}
		}
	}
	return offsetInfo
}

func (cle CommandLineEvaluator) Process(ctx context.Context, props ConfigProps, pi ProcessInfo, cr ConfigReader) (_ ProcessInfoResult, err error) {
	info := telemetryInfo{
		si: telemetry.ServiceInfo{
			Service: props.Service,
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

	offsetInfo := cle.findLangAndOffset(config.ServiceLanguage, props, pi)
	// if we can't figure out a language, we can't Process, so let's just return without an error, but
	// with found set to false
	if offsetInfo.language == "" {
		cle.Logger.Debug("cannot detect language")
		return ProcessInfoResult{
			ProcessInfo: pi,
			Found:       false,
		}, nil
	}
	info.ti.Language = offsetInfo.language
	lp, ok := cle.Languages[offsetInfo.language]
	if !ok {
		return ProcessInfoResult{}, fmt.Errorf("unknown language %s", offsetInfo.language)
	}

	// if we don't have an offset location, just check the whole command line to see if the process should be ignored
	var pos = offsetInfo.pos
	if pos == -1 {
		pos = 0
	}
	ff := pi.FindFile
	if ff == nil {
		ff = findFile
	}
	if lp.Ignore(pi.Args[pos:], pi.Envs, cle.IgnoredArguments, ff) {
		return ProcessInfoResult{}, IgnoreError{Language: offsetInfo.language}
	}

	info.ti.TracerVersion = lp.Version()
	if !IsInstalled(cle.InstallationLocations[offsetInfo.language]) {
		return ProcessInfoResult{}, MissingLanguageError{Language: offsetInfo.language}
	}

	// remove the generated service name if we shouldn't generate one
	if props.ServiceNameGenerated && !lp.GenerateDDService(pi.Args, pi.Envs) {
		props.Service = ""
		props.ServiceNameGenerated = false
	}

	var newArgs []string
	var additionalEnvs []string
	if offsetInfo.pos == -1 {
		// if this happens, we can set environment variables (based on the value set for the language property of the config),
		// but we can't fix the command line. This allows us to support .NET processes that aren't started with the
		// .net launcher and Go/C++ processes that are instrumented manually, but need to be configured.
		_, lsEnv := lp.LanguageSupport()
		_, additionalEnvs = lp.Configuration(config)
		additionalEnvs = append(additionalEnvs, lsEnv...)
		newArgs = pi.Args
	} else {
		var replaceArgs []string
		replaceArgs, additionalEnvs, err = buildArgsAndEnv(pi.Args[offsetInfo.pos:], config, lp)
		if err != nil {
			return ProcessInfoResult{
				ProcessInfo: pi,
				Found:       false,
			}, err
		}
		newArgs = append(pi.Args[:offsetInfo.pos], replaceArgs...)
	}

	// add any found DD_ENV, DD_SERVICE, DD_VERSION
	if props.Service != "" {
		additionalEnvs = append(additionalEnvs, "DD_SERVICE="+props.Service)
	}
	if props.Env != "" {
		additionalEnvs = append(additionalEnvs, "DD_ENV="+props.Env)
	}
	if props.Version != "" {
		additionalEnvs = append(additionalEnvs, "DD_VERSION="+props.Version)
	}

	// add the DD_INJECTION_ENABLED env var
	additionalEnvs = append(additionalEnvs, BuildDDInjectionEnabled(props))

	outEnvp := cle.buildOutEnvp(pi.Envs, additionalEnvs, config.OverrideEnvVars)

	return ProcessInfoResult{
		ProcessInfo: ProcessInfo{
			Args:     newArgs,
			Envs:     outEnvp,
			FileName: pi.FileName,
			FindFile: pi.FindFile,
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

func (cle CommandLineEvaluator) buildOutEnvp(existingEnvs []string, additionalEnvs []string, overrideEnvVars bool) []string {
	// the default config (BASIC) does not override, the others do
	m := map[string]string{}
	var existingInjectionEnabled string
	for _, v := range existingEnvs {
		key, value, _ := strings.Cut(v, "=")
		switch key {
		case "DD_INJECTION_ENABLED":
			existingInjectionEnabled = value
		case "LD_PRELOAD":
			m[key] = removeMuslPreloadLib(value)
		default:
			m[key] = value
		}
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
	for k, v := range m {
		outVal := k + "="
		if v != "" {
			outVal = outVal + v
		}
		outEnvp = append(outEnvp, outVal)
	}
	return outEnvp
}

// removeMuslPreloadLib removes the musl library from the value of LD_PRELOAD.
// if LD_PRELOAD is set to the musl library and the Java version isn't compatible with musl (relies on glibc-compat)
// then java crashes on startup. This is only the case when inside an Alpine image.
// We don't need LD_PRELOAD set to the musl library once the process has been found, so just remove it
func removeMuslPreloadLib(value string) string {
	pathToCut := fmt.Sprintf("%s/%s", BinaryInstallPath, "musl-launcher.preload.so")
	/*
			according to the man page for ld.so (https://man7.org/linux/man-pages/man8/ld.so.8.html),
		    the rules for multiple values in LD_PRELOAD are:

			    The items of the list can be separated by spaces or colons,
			    and there is no support for escaping either separator.
	*/
	var parts []string
	var curString bytes.Buffer
	for _, v := range value {
		switch v {
		case ' ', ':':
			curVal := curString.String()
			if curVal != pathToCut {
				parts = append(parts, curVal)
			}
			curString.Reset()
		default:
			curString.WriteRune(v)
		}
	}
	// and then for the last part
	curVal := curString.String()
	if curVal != pathToCut {
		parts = append(parts, curVal)
	}
	return strings.Join(parts, " ")
}

func IsInstalled(path string) bool {
	// check to see if path exists
	// (or at least there is no error when stating it).
	if _, err := os.Stat(path); err == nil {
		return true
	}
	return false
}

func buildArgsAndEnv(args []string, config Config, lp LangProcessor) ([]string, []string, error) {
	var outEnv []string
	var newArgs []string

	lsArgs, lsEnv := lp.LanguageSupport()
	configArgs, configEnv := lp.Configuration(config)

	outEnv = append(outEnv, lsEnv...)
	outEnv = append(outEnv, configEnv...)

	newArgs = append(newArgs, lsArgs...)
	newArgs = append(newArgs, configArgs...)

	var outArgs []string
	var inArgs = args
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
