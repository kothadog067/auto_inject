package preload_go

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/datadog/preload_go/enablement"
	"github.com/datadog/preload_go/libraryrequirements"
	"github.com/datadog/preload_go/telemetry"

	"go.uber.org/zap"
)

type MissingLanguageError struct {
	Language string
}

func (mle MissingLanguageError) Error() string {
	return fmt.Sprintf("%s: no language support found", mle.Language)
}

type IgnoreType int

const (
	IgnoreTypeNone IgnoreType = iota
	IgnoreTypeNotInstalled
	IgnoreTypeUserProc
	IgnoreTypeUserArg
	IgnoreTypeBuiltin
	IgnoreTypeBuiltinProc
	IgnoreTypeAlreadyInstrumented
	IgnoreTypeNotService
	IgnoreTypeBuiltinArg
	IgnoreTypeLibraryRequirementsHost
	IgnoreTypeLibraryRequirementsDeny
)

func (i IgnoreType) Reason() string {
	return ignoreTypeReason[i]
}

func ToSnakeCase(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), " ", "_")
}

type IgnoreError struct {
	Language string
	Type     IgnoreType
	Rule     string
}

var (
	ignoreTypeReason = map[IgnoreType]string{
		IgnoreTypeNone:                    "",
		IgnoreTypeNotInstalled:            "Not installed",
		IgnoreTypeUserProc:                "Process on user-specified ignore list",
		IgnoreTypeUserArg:                 "Argument on user-specified ignore list",
		IgnoreTypeBuiltinArg:              "Argument on builtin ignore list",
		IgnoreTypeBuiltin:                 "Builtin function",
		IgnoreTypeBuiltinProc:             "Builtin function",
		IgnoreTypeAlreadyInstrumented:     "Service is already instrumented",
		IgnoreTypeNotService:              "Not a service",
		IgnoreTypeLibraryRequirementsHost: "Unsupported host architecture combination",
		IgnoreTypeLibraryRequirementsDeny: "Unsupported command env argument",
	}

	ignoreTypeNoTelemetry = map[IgnoreType]bool{
		IgnoreTypeBuiltin:     true,
		IgnoreTypeBuiltinProc: true,
		IgnoreTypeBuiltinArg:  true,
	}
)

func (ie IgnoreError) Error() string {
	ignoreReason := ie.Type.Reason()
	if ignoreReason != "" {
		ignoreReason = ": " + ignoreReason
	}
	return fmt.Sprintf("skipping due to ignore rules for language %s%s", ie.Language, ignoreReason)
}

type LangProcessor interface {
	hasLibraryConfigurationSupport

	// LanguageSupport returns a slice of environment variables that are needed to enable language support
	LanguageSupport(pi ProcessInfo) ([]string, error)

	// Name returns the name of the processor used for telemetry, identification, etc.
	Name() string

	// Returns true if the process is a match for this language
	Match(props ConfigProps, pi ProcessInfo) bool

	// InstallationLocation returns the location where the tracer library is installed on the host file system
	InstallationLocation() string
	Version() string
	Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreType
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
	IC         InjectConfig
	tc         telemetry.Client
}

type InjectConfig struct {
	IgnoredArguments     IgnoredArguments
	InstallerPackagePath string
	DebRpmPackagePath    string
	ImmediateTelemetry   bool
	TelemetryURL         *url.URL
	Platform             Platform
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
	tc := NewTelemetryClient(logger)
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
		tc: tc,
		IC: ic,
	}
	return cle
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

func (cle CommandLineEvaluator) FlushTelemetry(ctx context.Context) {
	if err := cle.tc.Flush(ctx); err != nil {
		cle.Logger.Error("error flushing telemetry", zap.Error(err))
	}
}

type EnvError struct {
	Reason error
}

func (ee EnvError) Error() string {
	return fmt.Sprintf("error building env for library support: %v", ee.Reason)
}

func (ee EnvError) Unwrap() error {
	return ee.Reason
}

type LanguageSupportError struct {
	Reason error
}

func (lse LanguageSupportError) Error() string {
	return fmt.Sprintf("error generating language support: %v", lse.Reason)
}

func (lse LanguageSupportError) Unwrap() error {
	return lse.Reason
}

type SsiDisabledError struct{}

func (lse SsiDisabledError) Error() string {
	return "SSI has been disabled from rules"
}

type SsiRulesExecError struct {
	Reason error
}

func (sree SsiRulesExecError) Error() string {
	return fmt.Sprintf("error executing SSI rules: %v", sree.Reason)
}

func (sree SsiRulesExecError) Unwrap() error {
	return sree.Reason
}

func (cle CommandLineEvaluator) Process(ctx context.Context, props ConfigProps, pi ProcessInfo, config LibraryConfig) (res ProcessInfoResult, err error) {
	info := telemetry.TelemetryInfo{
		Si: telemetry.ServiceInfo{
			Service: props.ServiceProps.ConfigKey,
			Env:     props.Env,
			Version: props.Version,
		},
	}
	defer func() {
		if err != nil {
			if e := (IgnoreError{}); errors.As(err, &e) {
				// don't send telemetry for built-in ignored processes, for performance
				if !ignoreTypeNoTelemetry[e.Type] {
					var tags []string
					if e.Rule == "" {
						tags = []string{"reason:" + ToSnakeCase(e.Type.Reason())}
					} else {
						tags = []string{"reason:" + ToSnakeCase(e.Type.Reason()), "rule:" + ToSnakeCase(e.Rule)}
					}
					cle.tc.Incr(info, "inject.skip", 1, tags)
				}
			} else if e := (MissingLanguageError{}); errors.As(err, &e) {
				cle.tc.Incr(info, "inject.skip", 1, []string{"reason:library_not_installed"})
			} else if e := (EnvError{}); errors.As(err, &e) {
				cle.tc.Incr(info, "inject.error", 1, []string{"reason:error_building_env"})
			} else if e := (LanguageSupportError{}); errors.As(err, &e) {
				// in this case, want more details
				cle.tc.Incr(info, "inject.error", 1, []string{"reason:error_language_support_" + ToSnakeCase(e.Reason.Error())})
			} else {
				cle.tc.Incr(info, "inject.error", 1, []string{"reason:" + ToSnakeCase(e.Error())})
			}
		} else {
			cle.tc.Incr(info, "inject.success", 1, nil)
		}

		if cle.IC.ImmediateTelemetry {
			cle.FlushTelemetry(ctx)
		} else {
			res.SendTelemetry = func() {
				cle.FlushTelemetry(ctx)
			}
		}
	}()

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
	info.Ti.Language = lp.Name()
	info.Ti.TracerVersion = lp.Version()

	if !IsInstalled(lp.InstallationLocation()) {
		return ProcessInfoResult{}, MissingLanguageError{Language: lp.Name()}
	}

	rules, err := enablement.ReadRules(DatadogInstallerSSIConfigPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			cle.Logger.Debug("no ssi enablement rules found, continuing execution")
		} else {
			return ProcessInfoResult{}, SsiRulesExecError{Reason: err}
		}
	} else {
		cle.Logger.Info("read ssi enablement rules")
		argCmdline := ""
		if len(pi.Args) > 0 {
			// TODO escape shell args
			argCmdline = strings.Join(pi.Args[1:], " ")
		}
		decision, err := enablement.EnableInjection(rules, &enablement.MatchKeys{
			Executable:       pi.FileName,
			Args:             pi.Args,
			ArgCmdline:       argCmdline,
			Envs:             pi.Envs,
			DetectedLanguage: lp.Name(),
			Tags:             enablement.BuildTags(pi.Envs),
		})
		if err != nil {
			cle.Logger.Error("applying ssi enablement rules", zap.Error(err))
		}
		cle.Logger.Info("ssi enablement rules outcome", zap.String("decision", decision.String()))
		if decision == enablement.MatchBlock {
			return ProcessInfoResult{}, SsiDisabledError{}
		}
	}

	// Check if the process should be ignored based on libraryrequirements
	requirements := libraryrequirements.ParseRequirementsForInstallationLocation(lp.InstallationLocation(), cle.Logger)
	if requirements != nil {
		requireArgs := libraryrequirements.RequirementArgs{
			FileName: pi.FileName,
			Args:     pi.Args,
			Envs:     pi.Envs,
			Os:       libraryrequirements.OsInfo{OS: runtime.GOOS, Arch: runtime.GOARCH, Libc: pi.Libc},
		}

		if supported, rule := requirements.SupportedHost(requireArgs.Os); !supported {
			return ProcessInfoResult{}, IgnoreError{Language: info.Ti.Language, Type: IgnoreTypeLibraryRequirementsHost, Rule: rule}
		}

		if ignore, rule := requirements.IgnoreCommand(requireArgs); ignore {
			return ProcessInfoResult{}, IgnoreError{Language: info.Ti.Language, Type: IgnoreTypeLibraryRequirementsDeny, Rule: rule}
		}
	}

	// Check if the process should be ignored
	ff := pi.FindFile
	if ff == nil {
		ff = findFile
	}
	if ignoreType := lp.Ignore(pi.Args, pi.Envs, cle.IC.IgnoredArguments, ff); ignoreType != IgnoreTypeNone {
		return ProcessInfoResult{}, IgnoreError{Language: info.Ti.Language, Type: ignoreType}
	}

	// remove the generated service name if we shouldn't generate one
	if !lp.GenerateDDService(pi.Args, pi.Envs) {
		props.ServiceProps.DDName = ""
		props.ServiceNameGenerated = false
	}

	var cfgEnvs []string
	cfgEnvs, err = config.Build(lp)
	if err != nil {
		cle.Logger.Debug("error building initial env", zap.Error(err))
		return ProcessInfoResult{}, EnvError{Reason: err}
	}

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
		return ProcessInfoResult{}, LanguageSupportError{Reason: err}
	}

	hostTags := []string{}
	if rules != nil {
		hostTags = rules.HostTags
	}
	newEnvs := cle.buildOutEnvp(pi.Envs, cfgEnvs, lsEnvs, hostTags)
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

func (cle CommandLineEvaluator) buildOutEnvp(exitingEnvp []string, cfgEnvs []string, injectEnvs []string, hostTags []string) []EnvVar {
	m := map[string]string{}
	initialEnvs := map[string]string{}
	var ddTags string
	for _, v := range exitingEnvp {
		key, value, _ := strings.Cut(v, "=")
		if key == "DD_INJECTION_ENABLED" {
			continue
		}
		// mark spans with a tag to indicate they were injected and how they were injected
		if key == "DD_TAGS" {
			ddTags = value
		}
		m[key] = value
		initialEnvs[key] = value
	}

	for _, v := range cfgEnvs {
		key, value, _ := strings.Cut(v, "=")

		if key == "DD_TAGS" {
			ddTags = mergeTags(ddTags, value)
		}

		// Respect existing configuration values
		if _, ok := m[key]; !ok {
			m[key] = value
		}
	}
	ddTags = mergeTags(ddTags, fmt.Sprintf("_dd.injection.mode:%s", cle.IC.Platform))
	m["DD_TAGS"] = ddTags

	var ddHostTags string
	for _, tag := range hostTags {
		ddHostTags = mergeTags(ddHostTags, tag)
	}
	m["DD_HOST_TAGS"] = ddHostTags

	for _, v := range injectEnvs {
		key, value, _ := strings.Cut(v, "=")
		m[key] = value
	}

	updatedVars := make([]EnvVar, 0, len(m))
	for k, v := range m {
		if v != initialEnvs[k] {
			updatedVars = append(updatedVars, EnvVar{Key: k, Value: v})
		}
	}

	// add the forwarder path to the environment to tell the library where to find us
	// this is used for the library to reuse this process to submit telemetry before
	// the library is fully initialized.
	execName := os.Args[0]
	updatedVars = append(updatedVars, EnvVar{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: execName})
	return updatedVars
}

func mergeTags(tagsA, tagsB string) string {
	if tagsA == "" {
		return tagsB
	}
	if tagsB == "" {
		return tagsA
	}

	var sb strings.Builder
	sb.Grow(len(tagsA) + len(tagsB) + 1)
	sb.WriteString(tagsA)

	for _, tag := range strings.Split(tagsB, ",") {
		if strings.Contains(tagsA, tag) {
			continue
		}
		sb.WriteString(",")
		sb.WriteString(tag)
	}
	return sb.String()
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
