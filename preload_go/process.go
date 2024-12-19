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
	"time"

	"github.com/hashicorp/go-version"

	"github.com/datadog/preload_go/k8s"
	"github.com/datadog/preload_go/libraryrequirements"
	"github.com/datadog/preload_go/telemetry"

	"go.uber.org/zap"
)

type ProcessInfo struct {
	FileName        string
	Libc            libraryrequirements.LibC
	Args            []string
	Envs            []string
	CmdlineLanguage CmdlineLanguage
}

type ProcessInfoResult struct {
	Found         bool
	EnvsToUpdate  []EnvVar
	TelemetryTags []string
	SendTelemetry func()
}

type NoLanguageDetectedError struct {
	Language string
}

func (nlde NoLanguageDetectedError) Error() string {
	return "no language detected"
}

type MissingLanguageError struct {
	Language string
}

func (mle MissingLanguageError) Error() string {
	return fmt.Sprintf("%s: no language support found", mle.Language)
}

type SkipLanguageSupportError struct {
	ReasonTag string
	Reason    string
}

func (e SkipLanguageSupportError) Error() string {
	return fmt.Sprintf("skip injection: %s", e.Reason)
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

type IgnoreType int

const (
	IgnoreTypeNone IgnoreType = iota
	IgnoreTypeNotInstalled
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
	LanguageSupport(pi ProcessInfo) ([]EnvVar, error)

	// Name returns the name of the processor used for telemetry, identification, etc.
	Name() string

	// Returns true if the process is a match for this language
	Match(exeFile string) bool

	// InstallationLocation returns the location where the tracer library is
	// installed on the host file system.
	InstallationLocation() string
	Version() string
	Ignore(args []string, envs []string) IgnoreType
}

type CommandLineEvaluator struct {
	Logger                 *zap.Logger
	LangInterpretors       []LangProcessor
	BinaryMatcher          LangProcessor
	IC                     InjectConfig
	AgentLanguagesDetected *AgentLanguagesDetected

	tc telemetry.Client
}

type InjectConfig struct {
	InstallerPackagePath     string
	DebRpmPackagePath        string
	ImmediateTelemetry       bool
	TelemetryURL             *url.URL
	Platform                 Platform
	ShortcutDefaultDenyLists bool
}

func (ic InjectConfig) findInstallationLocation(
	logger *zap.Logger,
	pkgName, fileName string,
	debPackageDirs ...string,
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
		interpretors = []LangProcessor{&Python{logger, ic, nil}}
	case "nodejs":
		interpretors = []LangProcessor{&Node{logger, ic, nil}}
	case "jvm":
		interpretors = []LangProcessor{&Java{logger, ic, nil}}
	case "php":
		interpretors = []LangProcessor{&PHP{logger, ic, nil}}
	default:
		interpretors = []LangProcessor{
			&Ruby{logger, ic, nil},
			&PHP{logger, ic, nil}, // PHP Match() function covers case that are not detected in the preload library
			&DotNet{logger, ic, nil},
		}
	}

	return CommandLineEvaluator{
		Logger:                 logger,
		LangInterpretors:       interpretors,
		BinaryMatcher:          &DotNetBinary{&DotNet{logger, ic, nil}},
		tc:                     tc,
		IC:                     ic,
		AgentLanguagesDetected: GetAgentLanguagesDetectedFromEnv(logger),
	}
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

func (cle CommandLineEvaluator) FlushTelemetry(ctx context.Context) {
	if err := cle.tc.Flush(ctx); err != nil {
		cle.Logger.Error("error flushing telemetry", zap.Error(err))
	}
}

func (cle CommandLineEvaluator) languageTelemetryMetrics() []telemetry.Series {
	return cle.AgentLanguagesDetected.TelemetryMetrics()
}

func (cle CommandLineEvaluator) k8sStartupTimeMetrics() []telemetry.Series {
	if PlatformFromEnv() != PlatformK8s {
		return nil
	}

	cle.Logger.Debug("getting pod startup metrics")
	times, err := k8s.GetPodStartupTimes(k8s.Options{
		EnvVarName: "DD_INJECT_START_TIME",
		Dir:        "/opt/datadog-packages/datadog-apm-inject",
	})

	if err != nil {
		cle.Logger.Debug("error getting pod startup times", zap.Error(err))
		return nil
	}

	return times.Series(time.Now())
}

func (cle CommandLineEvaluator) processTelemetryMetrics(res ProcessInfoResult, err error) (telemetry.Series, bool) {
	if err == nil {
		return telemetry.Inc("inject.success", res.TelemetryTags...), true
	}

	if e := (IgnoreError{}); errors.As(err, &e) {
		if ignoreTypeNoTelemetry[e.Type] {
			return telemetry.Series{}, false
		}

		var tags []string
		if e.Rule == "" {
			tags = []string{"reason:" + ToSnakeCase(e.Type.Reason())}
		} else {
			tags = []string{"reason:" + ToSnakeCase(e.Type.Reason()), "rule:" + ToSnakeCase(e.Rule)}
		}
		return telemetry.Inc("inject.skip", tags...), true
	}

	if e := (NoLanguageDetectedError{}); errors.As(err, &e) {
		return telemetry.Inc("inject.skip", "reason:unknown_language"), true
	}

	if e := (MissingLanguageError{}); errors.As(err, &e) {
		return telemetry.Inc("inject.skip", "reason:library_not_installed"), true
	}

	if e := (LanguageSupportError{}); errors.As(err, &e) {
		if real := (SkipLanguageSupportError{}); errors.As(e, &real) {
			return telemetry.Inc("inject.skip", "reason:unsupported_"+ToSnakeCase(real.ReasonTag)), true
		} else {
			return telemetry.Inc("inject.error", "reason:error_language_support_"+ToSnakeCase(e.Reason.Error())), true
		}
	}

	return telemetry.Inc("inject.error", "reason:"+ToSnakeCase(err.Error())), true
}

func (cle CommandLineEvaluator) Process(ctx context.Context, pi ProcessInfo, config LibraryConfig) (res ProcessInfoResult, err error) {
	var info telemetry.Meta
	defer func() {
		if metric, submit := cle.processTelemetryMetrics(res, err); submit {
			metrics := []telemetry.Series{metric}
			if ms := cle.languageTelemetryMetrics(); len(ms) > 0 {
				metrics = append(metrics, ms...)
			}

			if ms := cle.k8sStartupTimeMetrics(); len(ms) > 0 {
				metrics = append(metrics, ms...)
			}

			cle.tc.Incr(info, metrics...)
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
			return ProcessInfoResult{}, NoLanguageDetectedError{}
		}
		lp = detected
	}

	cle.Logger.Debug(fmt.Sprintf("%v processor matched", lp.Name()))
	info.Language = lp.Name()
	info.TracerVersion = lp.Version()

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
			return ProcessInfoResult{}, IgnoreError{Language: info.Language, Type: IgnoreTypeLibraryRequirementsHost, Rule: rule}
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
					return ProcessInfoResult{}, IgnoreError{Language: info.Language, Type: IgnoreTypeLibraryRequirementsDeny, Rule: rule}
				}
			}
		}
	}

	// Check if the process should be ignored
	if ignoreType := lp.Ignore(pi.Args, pi.Envs); ignoreType != IgnoreTypeNone {
		return ProcessInfoResult{}, IgnoreError{Language: info.Language, Type: ignoreType}
	}

	cfgNewEnvs := config.Envs()
	runtimeEnvs, err := lp.LanguageSupport(pi)
	if err != nil {
		return ProcessInfoResult{}, LanguageSupportError{Reason: err}
	}
	return ProcessInfoResult{
		Found:         true,
		EnvsToUpdate:  cle.buildOutEnvp(pi.Envs, cfgNewEnvs, runtimeEnvs),
		TelemetryTags: successTags,
	}, nil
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

func (cle CommandLineEvaluator) buildOutEnvp(processEnvs []string, cfgEnvs []EnvVar, runtimeInjectEnvs []EnvVar) []EnvVar {
	outEnvp := make([]EnvVar, 0, len(processEnvs)+len(cfgEnvs)+len(runtimeInjectEnvs)+3)
	outEnvp = append(outEnvp, runtimeInjectEnvs...)
	outEnvp = append(outEnvp, EnvVar{Key: "DD_INJECTION_ENABLED", Value: "tracer"})
	outEnvp = append(outEnvp, EnvVar{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]})
	ddTags := EnvVar{Key: "DD_TAGS", Value: fmt.Sprintf("_dd.injection.mode:%s", cle.IC.Platform)}
	for _, v := range processEnvs {
		if !strings.HasPrefix(v, "DD_TAGS=") {
			continue
		}
		ddTags.Value = mergeTags(ddTags.Value, v[len("DD_TAGS="):])
		break
	}

	for _, cfgEnv := range cfgEnvs {
		if cfgEnv.Key == "DD_TAGS" {
			ddTags.Value = mergeTags(ddTags.Value, cfgEnv.Value)
			continue
		}
		outEnvp = append(outEnvp, cfgEnv)
	}

	outEnvp = append(outEnvp, ddTags)
	return outEnvp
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

func IsInstalled(location string) bool {
	// check to see if path exists
	// (or at least there is no error when stating it).
	if _, err := os.Stat(location); err == nil {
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
