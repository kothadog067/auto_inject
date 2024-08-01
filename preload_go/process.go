package preload_go

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/exp/maps"

	"github.com/datadog/preload_go/telemetry"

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
	LanguageSupport(pi ProcessInfo) ([]string, error)

	// Configuration takes in the loaded [LibraryConfig] and converts the configuration to the command
	// environment variables for this language
	Configuration(config LibraryConfig) []string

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
	PHP    []string `yaml:"PHP"`
}

type CommandLineEvaluator struct {
	Logger     *zap.Logger
	Processors []LangProcessor
	MS         telemetry.MetricSender
	IC         InjectConfig
}

type InjectConfig struct {
	IgnoredArguments     IgnoredArguments
	InstallerPackagePath string
	DebRpmPackagePath    string
	ImmediateTelemetry   bool
	TelemetryURL         *url.URL
	Platform             telemetry.Platform
}

func (ic InjectConfig) findInstallationLocation(logger *zap.Logger,
	pkgName, fileName string, debPackageDirs ...string,
) string {
	path, err := findUpdaterInstallationLocation(
		ic.InstallerPackagePath,
		pkgName,
		fileName,
	)
	if err == nil {
		logger.Debug("using oci path", zap.String("path", path))
		return path
	}

	if !os.IsNotExist(err) {
		logger.Debug("error evaluating oci path", zap.Error(err))
	}

	for _, packagePath := range debPackageDirs {
		path = filepath.Join(ic.DebRpmPackagePath, packagePath)
		_, err := os.Stat(path)
		if err == nil {
			logger.Debug("using deb/rpm path", zap.String("path", path))
			return path
		}
	}

	return path
}

func (ic InjectConfig) TelemetryClientConfig(logger *zap.Logger) telemetry.ClientConfig {
	url := ic.TelemetryURL
	if url == nil {
		url = agentURLFromEnv(logger)
	}
	switch url.Scheme {
	case "unix":
		socketPath := url.Path
		cleanPath := fmt.Sprintf("UDS_%s", strings.NewReplacer(":", "_", "/", "_", `\`, "_").Replace(socketPath))
		return telemetry.ClientConfig{
			URL:                  "http://" + cleanPath + "/telemetry/proxy/api/v2/apmtelemetry",
			UnixDomainSocketPath: socketPath,
		}
	default:
		return telemetry.ClientConfig{
			URL: url.String() + "/telemetry/proxy/api/v2/apmtelemetry",
		}
	}
}

func NewCommandLineEvaluator(logger *zap.Logger, ic InjectConfig) CommandLineEvaluator {
	cle := CommandLineEvaluator{
		Logger: logger,
		Processors: []LangProcessor{
			Java{logger, ic},
			Node{logger, ic},
			Python{logger, ic},
			DotNet{logger, ic},
			Ruby{logger, ic},
			PHP{logger, ic},
			BuildPackJava{Java{logger, ic}},
			PythonScript{Python{logger, ic}},
			RubyScript{Ruby{logger, ic}},
			DotNetBinary{DotNet{logger, ic}},
			PHPScript{PHP{logger, ic}},
		},
		MS: telemetry.MetricSender{
			Client:        telemetry.NewClient(ic.TelemetryClientConfig(logger), logger),
			TelemetryTags: []string{"injector_version:" + InjectorVersion},
		},
		IC: ic,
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
	err := f(ctx, cle.IC.Platform, info.si, info.ti)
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

func UpdateEnvs(oldEnvs []string, newEnvs []string) []string {
	retEnv := make([]string, len(oldEnvs))

	// Keep track of the new envs that were updated in-place so that they aren't added again.
	newEnvsAdded := make(map[string]bool, len(newEnvs))

	for i, oldEnv := range oldEnvs {
		retEnv[i] = oldEnv
		for _, newEnv := range newEnvs {
			newEnvName := strings.Split(newEnv, "=")[0]
			if strings.HasPrefix(oldEnv, newEnvName) {
				retEnv[i] = newEnv
				newEnvsAdded[newEnvName] = true
			}
		}
	}

	// Add the new vars that haven't been seen yet.
	for _, newEnv := range newEnvs {
		if _, ok := newEnvsAdded[strings.Split(newEnv, "=")[0]]; !ok {
			retEnv = append(retEnv, newEnv)
		}
	}
	return retEnv
}

func (cle CommandLineEvaluator) Process(ctx context.Context, props ConfigProps, pi ProcessInfo, config LibraryConfig) (res ProcessInfoResult, err error) {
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
		if cle.IC.ImmediateTelemetry {
			cle.telemetrySender(ctx, info)
		} else {
			res.SendTelemetry = func() {
				cle.telemetrySender(ctx, info)
			}
		}
	}()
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
	if lp.Ignore(pi.Args, pi.Envs, cle.IC.IgnoredArguments, ff) {
		return ProcessInfoResult{}, IgnoreError{Language: info.ti.Language}
	}

	// remove the generated service name if we shouldn't generate one
	if props.ServiceNameGenerated && !lp.GenerateDDService(pi.Args, pi.Envs) {
		props.ServiceProps.DDName = ""
		props.ServiceNameGenerated = false
	}

	var cfgEnvs []string
	// Add the language support and configuration to the environment
	cfgEnvs = lp.Configuration(config)
	// add any found DD_ENV, DD_SERVICE, DD_VERSION
	if props.ServiceProps.DDName != "" {
		cfgEnvs = append(cfgEnvs, "DD_SERVICE="+props.ServiceProps.DDName)
	}
	if props.Env != "" {
		cfgEnvs = append(cfgEnvs, "DD_ENV="+props.Env)
	}
	if props.Version != "" {
		cfgEnvs = append(cfgEnvs, "DD_VERSION="+props.Version)
	}

	// add the DD_INJECTION_ENABLED env var
	cfgEnvs = append(cfgEnvs, BuildDDInjectionEnabled(props))

	lsEnvs, err := lp.LanguageSupport(pi)
	if err != nil {
		return ProcessInfoResult{}, err
	}

	newEnvs := cle.buildOutEnvp(pi.Envs, cfgEnvs, lsEnvs)
	return ProcessInfoResult{
		ProcessInfo: ProcessInfo{
			FileName: pi.FileName,
			Args:     pi.Args,
		},
		Found:        true,
		EnvsToUpdate: newEnvs,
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
	Key   string
	Value string
}

// EnvVarsToString converts a slice of EnvVar structs into a slice of strings in the format "key=value".
func EnvVarsToString(envVars []EnvVar) []string {
	result := make([]string, 0, len(envVars))
	for _, envVar := range envVars {
		result = append(result, fmt.Sprintf("%s=%s", envVar.Key, envVar.Value))
	}
	return result
}

func (cle CommandLineEvaluator) buildOutEnvp(exitingEnvp []string, cfgEnvs []string, injectEnvs []string) []EnvVar {
	m := map[string]string{}
	initialEnvs := map[string]string{}
	var existingInjectionEnabled string
	var tags string
	for _, v := range exitingEnvp {
		key, value, _ := strings.Cut(v, "=")
		if key == "DD_INJECTION_ENABLED" {
			existingInjectionEnabled = value
			continue
		}
		// mark spans with a tag to indicate they were injected and how they were injected
		if key == "DD_TAGS" {
			tags = value
		}
		m[key] = value
		initialEnvs[key] = value
	}

	for _, v := range cfgEnvs {
		key, value, _ := strings.Cut(v, "=")

		if key == "DD_TAGS" {
			tags = tags + "," + value
		}

		// if there was already an injection enabled var, append on the values here
		if key == "DD_INJECTION_ENABLED" && existingInjectionEnabled != "" {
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

		// Respect existing configuration values
		if _, ok := m[key]; !ok {
			m[key] = value
		}
	}
	if tags != "" {
		tags += ","
	}
	tags += fmt.Sprintf("_dd.injection.mode:%s", cle.IC.Platform)
	m["DD_TAGS"] = tags

	for _, v := range injectEnvs {
		key, value, _ := strings.Cut(v, "=")
		m[key] = value
	}

	updatedVars := make([]EnvVar, 0, len(m))
	for k, v := range m {
		if v != initialEnvs[k] {
			updatedVars = append(updatedVars, EnvVar{Key: k, Value: v})
		}
		outVal := k + "="
		if v != "" {
			outVal = outVal + v
		}
	}
	return updatedVars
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
