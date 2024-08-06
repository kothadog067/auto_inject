package preload_go

import (
	"fmt"
	"os"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/datadog/preload_go/usm"

	"go.uber.org/zap"
)

type IgnoredArguments struct {
	Java   []string `yaml:"Java"`
	DotNet []string `yaml:"DotNet"`
	Python []string `yaml:"Python"`
	Node   []string `yaml:"Node"`
	Ruby   []string `yaml:"Ruby"`
	PHP    []string `yaml:"PHP"`
}

type LangProcessor interface {
	// LanguageSupport returns a slice of environment variables that are needed to enable language support
	LanguageSupport(pi ProcessInfo) ([]string, error)

	// Configuration takes in the loaded [LibraryConfig] and converts the configuration to the command
	// environment variables for this language
	Configuration(config ProcLibraryConfig) []string

	// Name returns the name of the processor used for telemetry, identification, etc.
	Name() string

	// Match returns true if the process is a match for this language
	Match(props ConfigProps, pi ProcessInfo) bool

	// InstallationLocation returns the location where the tracer library is installed on the host file system
	InstallationLocation() string
	Version() string
	Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreReason

	// HasUserDefinedService returns false if the service name is specified for this process else true
	HasUserDefinedService(args []string, envs []string) bool
}

type InjectError struct {
	Reason      string
	LibraryInfo LibraryInfo
	ServiceInfo ServiceInfo
}

func (ie InjectError) Error() string {
	return fmt.Sprintf("error injecting %s:%s sdk: %s", ie.LibraryInfo.Name, ie.LibraryInfo.Version, ie.Reason)
}

type MissingLanguageError struct {
	LibraryInfo LibraryInfo
}

func (mle MissingLanguageError) Error() string {
	return fmt.Sprintf("%s: no library package found", mle.LibraryInfo.Name)
}

type IgnoreReason int

const (
	IgnoreReasonNone                IgnoreReason = iota
	IgnoreReasonNotInstalled        IgnoreReason = iota
	IgnoreReasonUserProc            IgnoreReason = iota
	IgnoreReasonUserArg             IgnoreReason = iota
	IgnoreReasonBuiltin             IgnoreReason = iota
	IgnoreReasonBuiltinProc         IgnoreReason = iota
	IgnoreReasonAlreadyInstrumented IgnoreReason = iota
)

type IgnoreError struct {
	LibraryInfo LibraryInfo
	Reason      IgnoreReason
}

func (ie IgnoreError) Error() string {
	switch ie.Reason {
	case IgnoreReasonUserProc:
		return fmt.Sprintf("skipping due to user ignore proc rule for language %s", ie.LibraryInfo.Name)
	case IgnoreReasonUserArg:
		return fmt.Sprintf("skipping due to user ignore arg rule for language %s", ie.LibraryInfo.Name)
	case IgnoreReasonBuiltinProc:
		return "skipping due to builtin process ignore rule"
	case IgnoreReasonBuiltin:
		return "skipping due to builtin ignore rule"
	default:
		return "skipping due to unknown reason"
	}
}

func (ie IgnoreError) ReasonTag() string {
	switch ie.Reason {
	case IgnoreReasonUserProc:
		return "user_proc"
	case IgnoreReasonUserArg:
		return "user_args"
	case IgnoreReasonBuiltinProc:
		return "builtin_proc"
	case IgnoreReasonBuiltin:
		return "builtin"
	case IgnoreReasonAlreadyInstrumented:
		return "already_instrumented"
	default:
		return "unknown"
	}
}

// ProcInfo is information we have about the entity we're injecting into (process, container, etc)
type ProcInfo struct {
	FileName           string
	Args               []string
	Envs               []string
	Libc               LibC
	ContainerLabels    map[string]string
	ContainerNames     []string
	ContainerShortName string
	ContainerTag       string
}

type LibraryInfo struct {
	Name    string
	Version string
}

// InjectResult contains what needs to be injected
type InjectResult struct {
	EnvsToUpdate []EnvVar
	LibraryInfo
	ServiceInfo
}

// Inject returns the environment variables that need to be updated to inject the SDK and any additional updated
// sdk config into the process/container.
func Inject(logger *zap.Logger, ic InjectionConfig, pi ProcInfo) (InjectResult, error) {
	fileName := pi.FileName

	// check to see if the inFilename is on the built-in deny list
	if Deny(fileName, pi.Args) {
		return InjectResult{}, IgnoreError{
			Reason: IgnoreReasonBuiltinProc,
		}
	}

	// check to see if the inFilename and args comply with the user deny list patterns
	pat, err := isUserIgnoredProcess(fileName, ic.IgnoredProcesses)
	if err != nil {
		return InjectResult{}, err
	}
	if pat != "" {
		return InjectResult{}, IgnoreError{Reason: IgnoreReasonUserProc}
	}

	langProcs := []LangProcessor{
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
	}

	// Try to detect the language based on the command line, environment and config.
	lp, ok := matchProcessor(langProcs, pi)
	ir := InjectResult{
		LibraryInfo: LibraryInfo{
			Name:    lp.Name(),
			Version: lp.Version(),
		},
	}
	if !ok {
		return InjectResult{}, InjectError{Reason: "cannot detect language"}
	}

	if !isInstalled(lp.InstallationLocation()) {
		return InjectResult{}, MissingLanguageError{LibraryInfo: ir.LibraryInfo}
	}

	if i := lp.Ignore(pi.Args, pi.Envs, ic.IgnoredArguments, ic.FindFile); i != IgnoreReasonNone {
		return InjectResult{}, IgnoreError{Reason: i, LibraryInfo: ir.LibraryInfo}
	}

	lsEnvs, err := lp.LanguageSupport(ProcessInfo{
		FileName: pi.FileName,
		Libc:     pi.Libc,
		Args:     pi.Args,
		Envs:     pi.Envs,
		FindFile: findFile,
	})
	if err != nil {
		return InjectResult{}, InjectError{
			Reason:      "error getting language support",
			LibraryInfo: ir.LibraryInfo,
		}
	}

	// resolve the library config for this process
	libCfg, svcAdded := resolveLibraryConfig(logger, ic, lp, pi)
	if libCfg.Service != nil {
		ir.ServiceInfo.Name = *libCfg.Service
	}
	if libCfg.Env != nil {
		ir.ServiceInfo.Env = *libCfg.Env
	}
	if libCfg.Version != nil {
		ir.ServiceInfo.Version = *libCfg.Version
	}

	var envsToUpdate []string
	envsToUpdate = append(envsToUpdate, buildDDInjectionEnabled(svcAdded))
	envsToUpdate = append(envsToUpdate, generateDDTags(&libCfg))
	// it is the responsibility of the language processor to merge the envs to set with the envs to update
	envsToUpdate = append(envsToUpdate, lsEnvs...)
	envsToUpdate = append(envsToUpdate, libCfg.AdditionalEnvironmentVariables...)

	// envs to add if not already defined by the user
	var envsNoOverride []string
	envsNoOverride = append(envsNoOverride, lp.Configuration(libCfg)...)
	envsNoOverride = append(envsNoOverride, buildUSTEnvs(libCfg)...)

	// merge the envs to set with the envs to update
	envsToUpdate = append(envsToUpdate, newEnvs(pi.Envs, envsNoOverride)...)

	ir.EnvsToUpdate = envVarDelta(pi.Envs, envsToUpdate)
	return ir, nil
}

// newEnvs returns a new slice of environment variables that are not already defined in the existing slice
func newEnvs(envs []string, newEnvs []string) []string {
	envsMap := envSliceToMap(envs)
	for _, env := range newEnvs {
		key, _, _ := strings.Cut(env, "=")
		if _, ok := envsMap[key]; !ok {
			envs = append(envs, env)
		}
	}
	return envs
}

func generateDDTags(libCfg *ProcLibraryConfig) (ddtags string) {
	return fmt.Sprintf("DD_TAGS=%s", strings.Join(append(libCfg.TracingTags, "_dd.inject:true"), ","))
}

func envVarDelta(exitingEnvs []string, envsToAdd []string) []EnvVar {
	initialEnvs := envSliceToMap(exitingEnvs)
	updatedVars := make([]EnvVar, 0, len(envsToAdd))
	for _, e := range envsToAdd {
		k, v, _ := strings.Cut(e, "=")
		if oldV, ok := initialEnvs[k]; !ok || oldV != v {
			updatedVars = append(updatedVars, EnvVar{Key: k, Value: v})
		}
	}
	return updatedVars
}

type Env struct {
	Key   []byte `msgpack:"k"`
	Value []byte `msgpack:"v"`
}

// isUserIgnoredProcess checks the provided filename against the provided ignore patterns
// Due to this issue: https://github.com/golang/go/issues/11862 we decided to use doublestar instead of filepath.Match
func isUserIgnoredProcess(check string, ignoredProcessPatterns []string) (string, error) {
	for _, v := range ignoredProcessPatterns {
		match, err := doublestar.PathMatch(v, check)
		if err != nil {
			return "", err
		}
		if match {
			return v, err
		}

	}
	return "", nil
}

type ProcLibraryConfig struct {
	Service *string
	Env     *string
	Version *string

	TracingEnabled        *bool
	LogInjection          *bool
	HealthMetricsEnabled  *bool
	RuntimeMetricsEnabled *bool

	TracingSamplingRate            *float64
	TracingRateLimit               *int
	TracingTags                    []string
	TracingServiceMapping          []TracingServiceMapEntry
	TracingAgentTimeout            *int
	TracingHeaderTags              []TracingHeaderTagEntry
	TracingPartialFlushMinSpans    *int
	TracingDebug                   *bool
	TracingLogLevel                *string
	TracingMethods                 []string
	TracingPropagationStyleInject  []string
	TracingPropagationStyleExtract []string

	AdditionalEnvironmentVariables []string
}

type LibraryConfigEnv struct {
	Service *string
	Env     *string
	Version *string
	Tags    *[]string
}

func getLibraryConfigEnv(envs []string) LibraryConfigEnv {
	pc := LibraryConfigEnv{}
	for _, env := range envs {
		key, val, _ := strings.Cut(env, "=")
		switch key {
		case "DD_SERVICE":
			pc.Service = &val
		case "DD_ENV":
			pc.Env = &val
		case "DD_VERSION":
			pc.Version = &val
		case "DD_TAGS":
			// TODO: confirm all libs use ','
			pc.Tags = MakePointer(strings.Split(val, ","))
		}
	}
	return pc
}

const (
	dockerLabelEnv     = "com.datadoghq.tags.env"
	dockerLabelVersion = "com.datadoghq.tags.version"
	dockerLabelService = "com.datadoghq.tags.service"
)

// resolves the library config relevant to the process
func resolveLibraryConfig(logger *zap.Logger, ic InjectionConfig, lp LangProcessor, pi ProcInfo) (ProcLibraryConfig, bool) {
	var cfg ProcLibraryConfig
	// apply defaults
	if cfg.TracingEnabled == nil {
		cfg.TracingEnabled = MakePointer(true)
	}
	if cfg.LogInjection == nil {
		cfg.LogInjection = MakePointer(true)
	}
	if cfg.HealthMetricsEnabled == nil {
		cfg.HealthMetricsEnabled = MakePointer(true)
	}
	if cfg.RuntimeMetricsEnabled == nil {
		cfg.RuntimeMetricsEnabled = MakePointer(true)
	}

	// file config overrides default config completely if a file is present
	cfgFile := GetLegacyLibraryConfig(logger)
	if cfgFile != nil {
		cfg.TracingEnabled = cfgFile.Tracing
		cfg.LogInjection = cfgFile.LogInjection
		cfg.HealthMetricsEnabled = cfgFile.HealthMetrics
		cfg.RuntimeMetricsEnabled = cfgFile.RuntimeMetrics
		cfg.TracingAgentTimeout = cfgFile.TracingAgentTimeout
		cfg.TracingDebug = cfgFile.TracingDebug
		cfg.TracingHeaderTags = cfgFile.TracingHeaderTags
		cfg.TracingLogLevel = cfgFile.TracingLogLevel
		cfg.TracingMethods = cfgFile.TracingMethods
		cfg.TracingPartialFlushMinSpans = cfgFile.TracingPartialFlushMinSpans
		cfg.TracingPropagationStyleInject = cfgFile.TracingPropagationStyleInject
		cfg.TracingPropagationStyleExtract = cfgFile.TracingPropagationStyleExtract
		cfg.TracingRateLimit = cfgFile.TracingRateLimit
		cfg.TracingSamplingRate = cfgFile.TracingSamplingRate
		cfg.TracingServiceMapping = cfgFile.TracingServiceMapping
		cfg.TracingTags = cfgFile.TracingTags
		cfg.AdditionalEnvironmentVariables = filterDDEnvs(cfgFile.AdditionalEnvironmentVariables)
	}

	// container labels take priority over file if they are set
	for k, v := range pi.ContainerLabels {
		if k == dockerLabelEnv {
			cfg.Env = MakePointer(v)
		}
		if k == dockerLabelService {
			cfg.Service = MakePointer(v)
		}
		if k == dockerLabelVersion {
			cfg.Version = MakePointer(v)
		}
	}

	// env vars override file config setting by setting
	cfgEnv := getLibraryConfigEnv(pi.Envs)
	if cfgEnv.Service != nil {
		cfg.Service = cfgEnv.Service
	}
	if cfgEnv.Env != nil {
		cfg.Env = cfgEnv.Env
	}
	if cfgEnv.Version != nil {
		cfg.Version = cfgEnv.Version
	}
	if cfgEnv.Tags != nil {
		cfg.TracingTags = *cfgEnv.Tags
	}

	if cfg.Env == nil && ic.Env != "" {
		cfg.Env = MakePointer(ic.Env)
	}

	// TODO: container name as service
	// _, _, shortName, tag, err := SplitImageName(imageInfo.Name)
	// if err != nil {
	// 	cpf.Logger.Error("error processing docker image name; can't use image name", zap.Error(err))
	// }
	// // short image name (next priority)
	// if service == "" && shortName != "" {
	// 	service = shortName
	// 	serviceNameGenerated = true
	// }
	// if shortName wasn't set because SplitImageName errored out, we should use the container name
	// if service == "" && len(imageInfo.ContainerNames) > 0 {
	// 	service = imageInfo.ContainerNames[0]
	// 	if service != "" {
	// 		serviceNameGenerated = true
	// 	}
	// }

	// If no user defined service name, try to extract it from the process using USM
	svcAdded := false
	if cfg.Service == nil {
		// if there isn't a user defined service name then try to extract it from the process using USM
		if !lp.HasUserDefinedService(pi.Args, pi.Envs) {
			if meta, ok := usm.ExtractServiceMetadata(logger, pi.Args, pi.Envs); ok {
				// if it isn't multi-service then set the USM service name
				if len(meta.Name) > 0 && len(meta.AdditionalNames) == 0 {
					svcAdded = true
					cfg.Service = MakePointer(meta.Name)
					logger.Debug("using usm service name", zap.String("service_name", meta.Name))
				} else {
					logger.Debug("not using usm service name due to detected multi-service", zap.String("service_name", meta.Name), zap.Strings("additional_services", meta.AdditionalNames))
				}
			}
		}
	}
	return cfg, svcAdded
}

// filterDDEnvs returns a slice of environment variables that start with "DD_"
func filterDDEnvs(envs []AdditionalEnvironmentVariable) []string {
	var dds []string
	for _, e := range envs {
		if strings.HasPrefix(e.Key, "DD_") {
			dds = append(dds, fmt.Sprintf("%s=%s", e.Key, e.Value))
		}
	}
	return dds
}

func matchProcessor(processors []LangProcessor, pi ProcInfo) (LangProcessor, bool) {
	for _, p := range processors {
		// TODO: fix configprops
		if p.Match(ConfigProps{}, ProcessInfo{Libc: pi.Libc, FileName: pi.FileName, Args: pi.Args, Envs: pi.Envs, FindFile: findFile}) {
			return p, true
		}
	}
	return nil, false
}

func isInstalled(path string) bool {
	// check to see if path exists
	// (or at least there is no error when stating it).
	if _, err := os.Stat(path); err == nil {
		return true
	}
	return false
}

func buildUSTEnvs(lc ProcLibraryConfig) []string {
	envs := make([]string, 0, 4)
	if lc.Service != nil {
		envs = append(envs, fmt.Sprintf("DD_SERVICE=%s", *lc.Service))
	}
	if lc.Env != nil {
		envs = append(envs, fmt.Sprintf("DD_ENV=%s", *lc.Env))
	}
	if lc.Version != nil {
		envs = append(envs, fmt.Sprintf("DD_VERSION=%s", *lc.Version))
	}
	return envs
}

func buildDDInjectionEnabled(svcAdded bool) string {
	// possible things that can be specified here
	// service_name
	// tracer
	// profiler (future, not implemented)
	// asm (future, not implemented)
	injected := make([]string, 0, 4)
	injected = append(injected, "tracer")
	if svcAdded {
		injected = append(injected, "service_name")
	}
	return "DD_INJECTION_ENABLED=" + strings.Join(injected, ",")
}
