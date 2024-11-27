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

	"github.com/hashicorp/go-version"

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

type CmdlineLanguage struct {
	Language string
	Version  *version.Version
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
	// LanguageSupport returns a slice of environment variables that are needed to enable language support
	LanguageSupport(pi ProcessInfo) ([]string, error)

	// Name returns the name of the processor used for telemetry, identification, etc.
	Name() string

	// Returns true if the process is a match for this language
	Match(exeFile string) bool

	// InstallationLocation returns the location where the tracer library is installed on the host file system
	InstallationLocation() string
	Version() string
	Ignore(args []string, envs []string, ignoredArguments IgnoredArguments) IgnoreType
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
	Logger           *zap.Logger
	LangInterpretors []LangProcessor
	BinaryMatcher    LangProcessor
	IC               InjectConfig
	tc               telemetry.Client
}

type InjectConfig struct {
	IgnoredArguments         IgnoredArguments
	InstallerPackagePath     string
	DebRpmPackagePath        string
	ImmediateTelemetry       bool
	TelemetryURL             *url.URL
	Platform                 Platform
	ShortcutDefaultDenyLists bool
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

func NewCommandLineEvaluator(logger *zap.Logger, ic InjectConfig, cl CmdlineLanguage) CommandLineEvaluator {
	tc := NewTelemetryClient(logger)
	var interpretors []LangProcessor
	switch cl.Language {
	case "python":
		interpretors = []LangProcessor{Python{logger, ic}}
	case "nodejs":
		interpretors = []LangProcessor{Node{logger, ic}}
	case "jvm":
		interpretors = []LangProcessor{Java{logger, ic}}
	case "php":
		interpretors = []LangProcessor{PHP{logger, ic}}
	default:
		interpretors = []LangProcessor{
			Ruby{logger, ic},
			PHP{logger, ic}, // PHP Match() function covers case that are not detected in the preload library
			DotNet{logger, ic},
		}
	}

	cle := CommandLineEvaluator{
		Logger:           logger,
		LangInterpretors: interpretors,
		BinaryMatcher:    DotNetBinary{DotNet{logger, ic}},
		tc:               tc,
		IC:               ic,
	}
	return cle
}

func (cle CommandLineEvaluator) matchLanguage(exeFile string) (LangProcessor, bool) {
	if lp, ok := cle.matchInterpretor(exeFile); ok {
		return lp, true
	}
	if cle.BinaryMatcher.Match(exeFile) {
		return cle.BinaryMatcher, true
	}
	return nil, false
}

func (cle CommandLineEvaluator) matchInterpretor(exeFile string) (LangProcessor, bool) {
	for _, lp := range cle.LangInterpretors {
		if lp.Match(exeFile) {
			return lp, true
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
			cle.tc.Incr(info, "inject.success", 1, res.TelemetryTags)
		}

		if cle.IC.ImmediateTelemetry {
			cle.FlushTelemetry(ctx)
		} else {
			res.SendTelemetry = func() {
				cle.FlushTelemetry(ctx)
			}
		}
	}()

	var lp LangProcessor
	if pi.CmdlineLanguage.Language != "" && len(cle.LangInterpretors) == 1 {
		cle.Logger.Debug("Language already known, skipping detection")
		lp = cle.LangInterpretors[0]
	} else {
		detected, ok := cle.matchLanguage(pi.FileName)
		if !ok {
			cle.Logger.Debug("cannot detect language")
			return ProcessInfoResult{
				ProcessInfo: pi,
				Found:       false,
			}, nil
		}
		lp = detected
	}

	cle.Logger.Debug(fmt.Sprintf("%v processor matched", lp.Name()))
	info.Ti.Language = lp.Name()
	info.Ti.TracerVersion = lp.Version()

	if !IsInstalled(lp.InstallationLocation()) {
		return ProcessInfoResult{}, MissingLanguageError{Language: lp.Name()}
	}

	// Check if the process should be ignored based on libraryrequirements
	var successTags []string
	requirements := libraryrequirements.ParseRequirementsForInstallationLocation(lp.InstallationLocation(), cle.Logger)
	requireArgs := libraryrequirements.RequirementArgs{
		FileName: pi.FileName,
		Args:     pi.Args,
		Envs:     pi.Envs,
		Os:       libraryrequirements.OsInfo{OS: runtime.GOOS, Arch: runtime.GOARCH, Libc: pi.Libc},
	}
	if requirements != nil {
		if supported, rule := requirements.SupportedHost(requireArgs.Os); !supported {
			return ProcessInfoResult{}, IgnoreError{Language: info.Ti.Language, Type: IgnoreTypeLibraryRequirementsHost, Rule: rule}
		}
	}

	if cle.IC.ShortcutDefaultDenyLists {
		successTags = []string{"injection_forced:true", "reason:configurable_policies"}
	} else {
		if requirements != nil {
			if ignore, rule := requirements.IgnoreCommand(requireArgs); ignore {
				if overrideAndForceInjection(pi.Envs) {
					// If the customer explicitly wants to force injection, ignore the fact it's on the deny list
					// and add the following tags to the inject telemetry (assuming we get that far)
					successTags = []string{
						"injection_forced:true",
						"reason:" + ToSnakeCase(IgnoreTypeLibraryRequirementsDeny.Reason()),
						"rule:" + ToSnakeCase(rule)}
				} else {
					return ProcessInfoResult{}, IgnoreError{Language: info.Ti.Language, Type: IgnoreTypeLibraryRequirementsDeny, Rule: rule}
				}
			}
		}
	}

	// Check if the process should be ignored
	if ignoreType := lp.Ignore(pi.Args, pi.Envs, cle.IC.IgnoredArguments); ignoreType != IgnoreTypeNone {
		return ProcessInfoResult{}, IgnoreError{Language: info.Ti.Language, Type: ignoreType}
	}

	var cfgEnvs []string
	cfgEnvs, err = config.Build()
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

	newEnvs := cle.buildOutEnvp(pi.Envs, cfgEnvs, lsEnvs)
	return ProcessInfoResult{
		ProcessInfo: ProcessInfo{
			FileName: pi.FileName,
			Args:     pi.Args,
		},
		Found:         true,
		EnvsToUpdate:  newEnvs,
		TelemetryTags: successTags,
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

func overrideAndForceInjection(envars []string) bool {
	for _, envar := range envars {
		if envar == "DD_INJECT_FORCE=1" || envar == "DD_INJECT_FORCE=true" {
			return true
		}
	}
	return false
}
