package preload_go

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/inject"
	"github.com/datadog/preload_go/k8s"
	"github.com/datadog/preload_go/libraryrequirements"
	"github.com/datadog/preload_go/processor"
	"github.com/datadog/preload_go/telemetry"

	"go.uber.org/zap"
)

type (
	ProcessInfo = inject.Process
)

type ProcessInfoResult struct {
	Found         bool
	EnvsToUpdate  []env.Var
	TelemetryTags []string
	SendTelemetry func()
}

type CommandLineEvaluator struct {
	LangInterpretors       []processor.Processor
	BinaryMatcher          processor.Processor
	IC                     inject.Config
	AgentLanguagesDetected *k8s.AgentLanguagesDetected

	tc telemetry.Client
}

func NewCommandLineEvaluator(ic inject.Config, cl inject.CmdlineLanguage) CommandLineEvaluator {
	var (
		python = processor.NewPython(ic)
		nodejs = processor.NewNode(ic)
		java   = processor.NewJava(ic)
		php    = processor.NewPHP(ic)
		ruby   = processor.NewRuby(ic)
		dotnet = processor.NewDotNet(ic)
	)

	var interpretors []processor.Processor
	switch cl.Language {
	case "python":
		interpretors = []processor.Processor{
			python,
		}
	case "nodejs":
		interpretors = []processor.Processor{
			nodejs,
		}
	case "jvm":
		interpretors = []processor.Processor{
			java,
		}
	case "php":
		interpretors = []processor.Processor{
			php,
		}
	case "dotnet":
		interpretors = []processor.Processor{
			dotnet,
		}
	case "ruby":
		interpretors = []processor.Processor{
			ruby,
		}
	default:
		interpretors = []processor.Processor{
			php, // PHP Match() function covers case that are not detected in the preload library
			dotnet,
		}
	}

	return CommandLineEvaluator{
		LangInterpretors:       interpretors,
		BinaryMatcher:          &processor.DotNetBinary{DotNet: dotnet},
		tc:                     telemetry.NewDefaultClient(ic.Logger),
		IC:                     ic,
		AgentLanguagesDetected: k8s.GetAgentLanguagesDetectedFromEnv(ic.Logger),
	}
}

func (cle CommandLineEvaluator) matchLanguage(exeFile string) (processor.Processor, bool) {
	if lp, ok := cle.matchInterpretor(exeFile); ok {
		return lp, true
	}
	if cle.BinaryMatcher.Match(exeFile) {
		return cle.BinaryMatcher, true
	}
	return nil, false
}

func (cle CommandLineEvaluator) matchInterpretor(exeFile string) (processor.Processor, bool) {
	for _, lp := range cle.LangInterpretors {
		if lp.Match(exeFile) {
			return lp, true
		}
	}
	return nil, false
}

func (cle CommandLineEvaluator) FlushTelemetry(ctx context.Context) {
	if err := cle.tc.Flush(ctx); err != nil {
		cle.IC.Logger.Error("error flushing telemetry", zap.Error(err))
	}
}

func (cle CommandLineEvaluator) languageTelemetryMetrics() []telemetry.Series {
	return cle.AgentLanguagesDetected.TelemetryMetrics()
}

func (cle CommandLineEvaluator) k8sStartupTimeMetrics() []telemetry.Series {
	if telemetry.PlatformFromEnv() != telemetry.PlatformK8s {
		return nil
	}

	cle.IC.Logger.Debug("getting pod startup metrics")
	times, err := k8s.GetPodStartupTimes(k8s.Options{
		EnvVarName: "DD_INJECT_START_TIME",
		Dir:        "/opt/datadog-packages/datadog-apm-inject",
		Logger:     cle.IC.Logger,

		// RequireExclusive will make sure that we MUST have an
		// exclusive lock on the file before we are able to send startup latencies...
		//
		// We are waiting to turn this on because we only have a RO fs until
		// https://github.com/DataDog/datadog-agent/pull/32828
		// goes out.
		//
		// And we need substantial coverage before this is meaningful.
		RequireExclusive: false,
	})
	if err != nil {
		cle.IC.Logger.Debug("error getting pod startup times", zap.Error(err))
		return nil
	}

	if times == nil {
		cle.IC.Logger.Debug("no startup latency telemetry to send")
		return nil
	}

	return times.Series(time.Now())
}

func (cle CommandLineEvaluator) processTelemetryMetrics(res ProcessInfoResult, err error) (telemetry.Series, bool) {
	if err == nil {
		return telemetry.Inc("inject.success", res.TelemetryTags...), true
	}

	if e := (processor.IgnoreError{}); errors.As(err, &e) {
		if processor.IgnoreTypeNoTelemetry[e.Type] {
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

	if e := (processor.NoLanguageDetectedError{}); errors.As(err, &e) {
		return telemetry.Inc("inject.skip", "reason:unknown_language"), true
	}

	if e := (processor.MissingLanguageError{}); errors.As(err, &e) {
		return telemetry.Inc("inject.skip", "reason:library_not_installed"), true
	}

	if e := (processor.LanguageSupportError{}); errors.As(err, &e) {
		if real := (processor.SkipLanguageSupportError{}); errors.As(e, &real) {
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

	var lp processor.Processor
	if pi.CmdlineLanguage.Language != "" && len(cle.LangInterpretors) == 1 {
		cle.IC.Logger.Debug("Language already known, skipping detection")
		lp = cle.LangInterpretors[0]
	} else {
		detected, ok := cle.matchLanguage(pi.FileName)
		if !ok {
			cle.IC.Logger.Debug("cannot detect language")
			return ProcessInfoResult{}, processor.NoLanguageDetectedError{}
		}
		lp = detected
	}

	cle.IC.Logger.Debug(fmt.Sprintf("%v processor matched", lp.Name()))
	info.Language = lp.Name()
	info.TracerVersion = lp.Version()

	if !IsInstalled(lp.InstallationLocation()) {
		return ProcessInfoResult{}, processor.MissingLanguageError{Language: lp.Name()}
	}

	// Check if the process should be ignored based on libraryrequirements
	var successTags []string
	requirements := libraryrequirements.ParseRequirementsForInstallationLocation(
		lp.InstallationLocation(), cle.IC.Logger)
	requireArgs := libraryrequirements.RequirementArgs{
		FileName: pi.FileName,
		Args:     pi.Args,
		Envs:     pi.Envs,
		Os:       libraryrequirements.OsInfo{OS: runtime.GOOS, Arch: runtime.GOARCH, Libc: pi.Libc},
	}
	if requirements != nil {
		if supported, rule := requirements.SupportedHost(requireArgs.Os); !supported {
			return ProcessInfoResult{}, processor.IgnoreError{
				Language: info.Language,
				Type:     processor.IgnoreTypeLibraryRequirementsHost,
				Rule:     rule,
			}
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
						"reason:" + ToSnakeCase(processor.IgnoreTypeLibraryRequirementsDeny.Reason()),
						"rule:" + ToSnakeCase(rule),
					}
				} else {
					return ProcessInfoResult{}, processor.IgnoreError{
						Language: info.Language,
						Type:     processor.IgnoreTypeLibraryRequirementsDeny,
						Rule:     rule,
					}
				}
			}
		}
	}

	// Check if the process should be ignored
	if ignoreType := lp.Ignore(pi.Args, pi.Envs); ignoreType != processor.IgnoreTypeNone {
		return ProcessInfoResult{}, processor.IgnoreError{
			Language: info.Language,
			Type:     ignoreType,
		}
	}

	cfgNewEnvs := config.Envs()
	runtimeEnvs, err := lp.LanguageSupport(pi)
	if err != nil {
		return ProcessInfoResult{}, processor.LanguageSupportError{
			Reason: err,
		}
	}
	return ProcessInfoResult{
		Found:         true,
		EnvsToUpdate:  cle.buildOutEnvp(pi.Envs, cfgNewEnvs, runtimeEnvs),
		TelemetryTags: successTags,
	}, nil
}

func (cle CommandLineEvaluator) buildOutEnvp(processEnvs []string, cfgEnvs []env.Var, runtimeInjectEnvs []env.Var) []env.Var {
	outEnvp := make([]env.Var, 0, len(processEnvs)+len(cfgEnvs)+len(runtimeInjectEnvs)+3)
	outEnvp = append(outEnvp, runtimeInjectEnvs...)
	outEnvp = append(outEnvp, env.Var{Key: "DD_INJECTION_ENABLED", Value: "tracer"})
	outEnvp = append(outEnvp, env.Var{Key: "DD_TELEMETRY_FORWARDER_PATH", Value: os.Args[0]})
	ddTags := env.Var{Key: "DD_TAGS", Value: fmt.Sprintf("_dd.injection.mode:%s", cle.IC.Platform)}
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
	_, err := os.Stat(location)
	return err == nil || !errors.Is(err, os.ErrNotExist)
}

func overrideAndForceInjection(envars []string) bool {
	for _, envar := range envars {
		if envar == "DD_INJECT_FORCE=1" || envar == "DD_INJECT_FORCE=true" {
			return true
		}
	}
	return false
}

func ToSnakeCase(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), " ", "_")
}
