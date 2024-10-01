package preload_go

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"

	"github.com/hashicorp/go-version"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/reader"

	"github.com/valyala/fastjson"
)

func mergeEnvVar(env string, val string, sep string, maxlen int, prepend bool) (string, error) {
	name, oldVal, _ := strings.Cut(env, "=")
	if name == "" {
		return env, nil
	}
	if maxlen > 0 && len(oldVal)+len(sep)+len(val) > maxlen {
		return "", fmt.Errorf("env var %s is too long to merge", name)
	}
	var newValue string
	if prepend {
		newValue = fmt.Sprintf("%s%s%s", val, sep, oldVal)

	} else {
		newValue = fmt.Sprintf("%s%s%s", oldVal, sep, val)
	}
	return fmt.Sprintf("%s=%s", name, newValue), nil
}

type envValMerge struct {
	Name, Val, Sep string
	// if true, replace the value entirely if it already exists, rather than merging
	Replace bool
	// if true, prepend the new value to the existing value, rather than appending
	Prepend bool
	MaxLen  int
}

func mergedEnvVars(envs []string, toMerge []envValMerge) ([]string, error) {
	mergedEnvs := make([]string, 0, len(toMerge))
	for _, v := range toMerge {
		found := false
		for _, env := range envs {
			if !v.Replace && strings.HasPrefix(env, v.Name+"=") {
				m, err := mergeEnvVar(env, v.Val, v.Sep, v.MaxLen, v.Prepend)
				if err != nil {
					return nil, err
				}
				mergedEnvs = append(mergedEnvs, m)
				found = true
				// We don't break here because there can be multiple env vars with the same name in the env
			}
		}
		if !found {
			mergedEnvs = append(mergedEnvs, fmt.Sprintf("%s=%s", v.Name, v.Val))
		}
	}
	return mergedEnvs, nil
}

type DotNet struct {
	logger *zap.Logger
	ic     InjectConfig
}

func (d DotNet) Version() string {
	return versionForInstallationLocation(d, d.logger)
}

func (DotNet) Name() string {
	return "dotnet"
}

func (d DotNet) Match(_ ConfigProps, pi ProcessInfo) bool {
	return filepath.Base(pi.FileName) == "dotnet"
}

func (DotNet) GenerateDDService([]string, []string) bool {
	return true
}

const datadogDotNetInstrumented = "Datadog.Trace.ClrProfiler.Native"

func (d DotNet) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreType {
	// if it's just the word `dotnet` by itself, don't instrument
	if len(args) == 1 && args[0] == "dotnet" {
		return IgnoreTypeNotService
	}

	ignoreArgs := map[string]bool{
		"build":   true,
		"clean":   true,
		"restore": true,
		"publish": true,
	}

	/*
			From Kevin Gosse:
			- CORECLR_ENABLE_PROFILING=1
		    - CORECLR_PROFILER_PATH environment variables set
		      (it means that a profiler is attached, it doesn't really matter if it's ours or another vendor)
	*/
	// don't instrument if the tracer is already installed
	foundFlags := 0
	for _, v := range envs {
		if strings.HasPrefix(v, "CORECLR_PROFILER_PATH") {
			foundFlags |= 1
		}
		if v == "CORECLR_ENABLE_PROFILING=1" {
			foundFlags |= 2
		}
	}
	if foundFlags == 3 {
		return IgnoreTypeAlreadyInstrumented
	}

	if len(args) > 1 {

		// Ignore only if the first arg match with the ignore list
		if ignoreArgs[args[1]] {
			return IgnoreTypeNotService
		}
		// Check to see if there's a DLL on the command line that contain the string Datadog.Trace.ClrProfiler.Native
		// If so, it's already instrumented with Datadog, ignore the process
		for _, v := range args[1:] {
			if strings.HasSuffix(v, ".dll") {
				if f, ok := findFile(v); ok {
					defer f.Close()
					offset, err := reader.Index(f, datadogDotNetInstrumented)
					if offset != -1 && err == nil {
						return IgnoreTypeAlreadyInstrumented
					}
				}
			}
		}
	}

	if len(args) >= 1 {
		// does the binary contain the string Datadog.Trace.ClrProfiler.Native (this should cover all single-file deployments)
		// if so, it's already instrumented with Datadog, ignore the process
		if f, ok := findFile(args[0]); ok {
			defer f.Close()
			offset, err := reader.Index(f, datadogDotNetInstrumented)
			if offset != -1 && err == nil {
				return IgnoreTypeAlreadyInstrumented
			}
		}

		// check if there's a .dll in the directory with the same name as the binary used to launch it
		// if so, check if it has the Datadog.Trace.ClrProfiler.Native string
		// if so, it's already instrumented with Datadog, ignore the process
		if f, ok := findFile(args[0] + ".dll"); ok {
			defer f.Close()
			offset, err := reader.Index(f, datadogDotNetInstrumented)
			if offset != -1 && err == nil {
				return IgnoreTypeAlreadyInstrumented
			}
		}

	}

	// does the application folder contain the file Datadog.Trace.dll (this should cover "classic" deployments)
	// if so, it's already instrumented with Datadog, ignore the process
	if f, ok := findFile("Datadog.Trace.dll"); ok {
		f.Close()
		return IgnoreTypeAlreadyInstrumented
	}

	return IgnoreUserArgs(args, ignoredArguments.DotNet)
}

const dotnetSO = "Datadog.Trace.ClrProfiler.Native.so"

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (d DotNet) InstallationLocation() string {
	return d.ic.findInstallationLocation(
		d.logger,
		"datadog-apm-library-dotnet", dotnetSO,
		"dotnet",
	)
}

type DotNetCoreEnvironmentInfo struct {
	LibVersion           string
	InstallationLocation string
	OS                   string
	Libc                 string
	Arch                 string
}

func dotNetCoreIsSupportedEnvironment(env DotNetCoreEnvironmentInfo) (bool, error) {
	if env.OS != "linux" {
		return false, errors.New("unsupported .NET platform")
	}

	if env.Libc == "musl" {
		if env.Arch == "x64" {
			// linux-musl-x64
			return true, nil
		}
	} else {
		if env.Arch == "x64" || env.Arch == "arm64" {
			// linux-x64, linux-arm64
			return true, nil
		}
	}

	return false, errors.New("unsupported .NET architecture")
}

func dotNetCoreCLRProfilerPath(env DotNetCoreEnvironmentInfo) (string, error) {
	if supported, err := dotNetCoreIsSupportedEnvironment(env); !supported {
		return "", err
	}

	// .NET added support for both C-runtimes in 2.56.0, but requires pointing
	// to arch-specific folders, to make sure we use the right libc version.
	// In 3.0.0 we use universal binaries, so point to the root folder instead
	userArchSpecificFolder := false

	if env.LibVersion == "" {
		userArchSpecificFolder = false
	} else if pv, err := version.NewVersion(env.LibVersion); err != nil {
		return "", errors.New("invalid .NET version: " + env.LibVersion)
	} else if pv.GreaterThanOrEqual(version.Must(version.NewVersion("2.56.0"))) && pv.LessThan(version.Must(version.NewVersion("3.0.0"))) {
		userArchSpecificFolder = true
	}

	if userArchSpecificFolder {
		subDir := env.OS
		if env.Libc == "musl" {
			subDir += "-" + env.Libc
		}
		subDir += "-" + env.Arch
		return filepath.Join(env.InstallationLocation, subDir, dotnetSO), nil
	} else {
		return filepath.Join(env.InstallationLocation, dotnetSO), nil
	}
}

func dotNetCoreLdPreloadPath(env DotNetCoreEnvironmentInfo) string {
	// This should already have been checked, but play it safe, as incorrectly
	// returning a path on an unsupported platform will cause crashes
	if supported, err := dotNetCoreIsSupportedEnvironment(env); !supported || err != nil {
		return ""
	}

	// It is only safe to enable LD_PRELOAD when we _know_ the file exists
	// and that it is supported on the arch/libc combination.
	// 3.0.0 uses universal binaries for the LD_PRELOAD binary, so it is only
	// safe to enable in 3.0.0+
	if env.LibVersion == "" {
		return ""
	} else if pv, err := version.NewVersion(env.LibVersion); err != nil {
		return ""
	} else if pv.LessThan(version.Must(version.NewVersion("3.0.0"))) {
		return ""
	}

	return filepath.Join(env.InstallationLocation, "continuousprofiler", "Datadog.Linux.ApiWrapper.x64.so")
}

func (d DotNet) LanguageSupport(pi ProcessInfo) ([]string, error) {
	libc := "glibc"
	if pi.Libc.IsMusl() {
		libc = "musl"
	}

	// "Fix" for mapping GOARCH to .NET arch
	arch := runtime.GOARCH
	if runtime.GOARCH == "amd64" {
		arch = "x64"
	}

	envInfo := DotNetCoreEnvironmentInfo{
		LibVersion:           d.Version(),
		InstallationLocation: d.InstallationLocation(),
		OS:                   runtime.GOOS,
		Libc:                 libc,
		Arch:                 arch}
	coreCLRProfilerPath, err := dotNetCoreCLRProfilerPath(envInfo)
	if err != nil {
		return nil, err
	}

	envVars := []string{
		"DD_DOTNET_TRACER_HOME=" + d.InstallationLocation(),
		"CORECLR_ENABLE_PROFILING=1",
		"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
		"CORECLR_PROFILER_PATH=" + coreCLRProfilerPath,
	}

	ldPreloadPath := dotNetCoreLdPreloadPath(envInfo)

	if ldPreloadPath == "" {
		// Expected when LD_PRELOAD is not supported in this environment
		return envVars, nil
	}

	merged, err := mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name:   "LD_PRELOAD",
			Val:    ldPreloadPath,
			Sep:    " ",
			MaxLen: 1024,
			// We must prepend LD_PRELOAD to ensure that the wrapper is loaded first
			Prepend: true,
		},
	})
	if err != nil {
		return nil, err
	}

	return append(envVars, merged...), nil
}

func (DotNet) LibraryConfigurationSupport() LibraryConfigurationSupport {
	return LibraryConfigurationSupport{
		UseAdditionalEnvironmentVariables: true,
		Fields: LibraryConfigurationSupportFields{
			libraryConfigFieldTracingEnabled:                 supportedField("DD_TRACE_ENABLED"),
			libraryConfigFieldLogInjection:                   supportedField("DD_LOGS_INJECTION"),
			libraryConfigFieldHealthMetrics:                  unsupportedField(),
			libraryConfigFieldRuntimeMetrics:                 supportedField("DD_RUNTIME_METRICS_ENABLED"),
			libraryConfigFieldTracingSamplingRate:            supportedField("DD_TRACE_SAMPLE_RATE"),
			libraryConfigFieldTracingRateLimit:               supportedField("DD_TRACE_RATE_LIMIT"),
			libraryConfigFieldTracingTags:                    supportedField("DD_TAGS"),
			libraryConfigFieldTracingServiceMapping:          supportedField("DD_TRACE_SERVICE_MAPPING"),
			libraryConfigFieldTracingAgentTimeout:            unsupportedField(),
			libraryConfigFieldTracingHeaderTags:              supportedField("DD_TRACE_HEADER_TAGS"),
			libraryConfigFieldTracingPartialFlushMinSpans:    supportedField("DD_TRACE_PARTIAL_FLUSH_MIN_SPANS"),
			libraryConfigFieldTracingDebug:                   supportedField("DD_TRACE_DEBUG"),
			libraryConfigFieldTracingLogLevel:                unsupportedField(),
			libraryConfigFieldTracingMethods:                 supportedField("DD_TRACE_METHODS"),
			libraryConfigFieldTracingPropagationStyleInject:  supportedField("DD_PROPAGATION_STYLE_INJECT"),
			libraryConfigFieldTracingPropagationStyleExtract: supportedField("DD_PROPAGATION_STYLE_EXTRACT"),
		},
	}
}

// IgnoreUserArgs is a common function to check if the command args match with the ignored args
// Simple example, we can set the parameter "-Dparam=1", and if we find this parameter as the command args, we won't inject the library.
func IgnoreUserArgs(args []string, ignoredUserArgs []string) IgnoreType {

	if len(ignoredUserArgs) == 0 {
		return IgnoreTypeNone
	}

	argMap := map[string]bool{}
	for _, v := range args {
		argMap[v] = true
	}
	for _, v := range ignoredUserArgs {
		if argMap[v] {
			return IgnoreTypeUserArg
		}
	}

	return IgnoreTypeNone
}

func validVersion(str string) bool {
	if len(str) == 0 {
		return true
	}
	parts := strings.Split(str, ".")
	for _, v := range parts {
		for _, c := range v {
			if !unicode.IsNumber(c) {
				return false
			}
		}
	}
	return true
}

type Python struct {
	logger *zap.Logger
	ic     InjectConfig
}

func (p Python) Version() string {
	return versionForInstallationLocation(p, p.logger)
}

func (Python) Name() string {
	return "python"
}

func (p Python) Match(_ ConfigProps, pi ProcessInfo) bool {
	baseName := filepath.Base(pi.FileName)
	if strings.HasPrefix(baseName, "python") {
		suffix := baseName[6:]
		return validVersion(suffix)
	}
	return false
}

func (Python) GenerateDDService([]string, []string) bool {
	return true
}

func (Python) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreType {
	// check the command line for .py, see if it contains AnsiballZ
	for _, v := range args {
		if strings.HasSuffix(v, ".py") && strings.Contains(v, "AnsiballZ") {
			return IgnoreTypeNotService
		}
	}
	return IgnoreUserArgs(args, ignoredArguments.Python)
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (p Python) InstallationLocation() string {
	return p.ic.findInstallationLocation(
		p.logger,
		"datadog-apm-library-python", "version",
		"python",
	)
}

// LanguageSupport sets up the environment to make the datadog python library available
func (p Python) LanguageSupport(pi ProcessInfo) ([]string, error) {
	return mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name: "PYTHONPATH",
			Val:  p.InstallationLocation(),
			Sep:  ":",
		},
	})
}

func (Python) LibraryConfigurationSupport() LibraryConfigurationSupport {
	return LibraryConfigurationSupport{
		UseAdditionalEnvironmentVariables: true,
		Fields: map[libraryConfigField]libraryConfigFieldSupport{
			libraryConfigFieldTracingEnabled:                 supportedField("DD_TRACE_ENABLED"),
			libraryConfigFieldLogInjection:                   supportedField("DD_LOGS_INJECTION"),
			libraryConfigFieldRuntimeMetrics:                 supportedField("DD_RUNTIME_METRICS_ENABLED"), // beta
			libraryConfigFieldTracingSamplingRate:            supportedField("DD_TRACE_SAMPLE_RATE"),
			libraryConfigFieldTracingRateLimit:               supportedField("DD_TRACE_RATE_LIMIT"),
			libraryConfigFieldTracingTags:                    supportedField("DD_TAGS"),
			libraryConfigFieldTracingAgentTimeout:            supportedField("DD_TRACE_AGENT_TIMEOUT_SECONDS"),
			libraryConfigFieldTracingServiceMapping:          supportedField("DD_SERVICE_MAPPING"),
			libraryConfigFieldTracingHeaderTags:              supportedField("DD_TRACE_HEADER_TAGS"),
			libraryConfigFieldTracingPartialFlushMinSpans:    supportedField("DD_TRACE_PARTIAL_FLUSH_MIN_SPANS"),
			libraryConfigFieldTracingDebug:                   supportedField("DD_TRACE_DEBUG"),
			libraryConfigFieldTracingPropagationStyleInject:  supportedField("DD_TRACE_PROPAGATION_STYLE_INJECT"),
			libraryConfigFieldTracingPropagationStyleExtract: supportedField("DD_TRACE_PROPAGATION_STYLE_EXTRACT"),

			libraryConfigFieldHealthMetrics:   unsupportedField(),
			libraryConfigFieldTracingLogLevel: unsupportedField(),
			libraryConfigFieldTracingMethods:  unsupportedField(),
		},
	}
}

type Node struct {
	logger *zap.Logger
	ic     InjectConfig
}

func (n Node) Version() string {
	return versionForInstallationLocation(n, n.logger)
}

func (Node) Name() string {
	return "nodejs"
}

func (n Node) Match(_ ConfigProps, pi ProcessInfo) bool {
	name := filepath.Base(pi.FileName)
	for _, x := range []string{"node", "nodemon"} {
		if name == x {
			return true
		}
	}
	return false
}

func (Node) GenerateDDService([]string, []string) bool {
	return true
}

func (n Node) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreType {
	// first check if we should ignore based on args
	if ignoreReason := IgnoreUserArgs(args, ignoredArguments.Node); ignoreReason != IgnoreTypeNone {
		return ignoreReason
	}

	// check package.json, see if it has dd-trace in it.
	// first find it
	wd := ""
	for _, v := range envs {
		if strings.HasPrefix(v, "PWD=") {
			_, wd, _ = strings.Cut(v, "=")
			break
		}
	}
	if wd == "" {
		// don't know the working directory, just quit
		n.logger.Debug("unable to determine working directory, assuming injection should happen")
		return IgnoreTypeNone
	}

	// find package.json, see if already instrumented
	// whatever is the first package.json that we find, we use
	// we keep checking up to the root of the file system
	for curWD := filepath.Clean(wd); len(curWD) > 1; curWD = filepath.Dir(curWD) {
		curPkgJson := curWD + string(filepath.Separator) + "package.json"
		f, err := os.Open(curPkgJson)
		// this error means the file isn't there, so check parent directory
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				n.logger.Debug("package.json not found", zap.String("path", curPkgJson))
			} else {
				n.logger.Debug("error opening package.json", zap.String("path", curPkgJson), zap.Error(err))
			}
			continue
		}
		offset, err := reader.Index(f, `"dd-trace"`)
		if err != nil {
			n.logger.Debug("error reading package.json", zap.String("path", curPkgJson), zap.Error(err))
			_ = f.Close()
			continue
		}
		if offset != -1 {
			_ = f.Close()
			return IgnoreTypeAlreadyInstrumented
		}
		// intentionally ignoring error here
		_ = f.Close()
		return IgnoreTypeNone
	}

	return IgnoreTypeNone
}

const nodeInitJS = "/node_modules/dd-trace/init.js"

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (n Node) InstallationLocation() string {
	return n.ic.findInstallationLocation(
		n.logger,
		"datadog-apm-library-js", nodeInitJS,
		"nodejs", "js",
	)
}

func (n Node) LanguageSupport(pi ProcessInfo) ([]string, error) {
	return mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name: "NODE_OPTIONS",
			Val:  fmt.Sprintf("--require %s", strings.TrimSuffix(filepath.Join(n.InstallationLocation(), nodeInitJS), ".js")),
			Sep:  " ",
		},
	})
}

func (Node) LibraryConfigurationSupport() LibraryConfigurationSupport {
	return LibraryConfigurationSupport{
		UseAdditionalEnvironmentVariables: true,
		Fields: map[libraryConfigField]libraryConfigFieldSupport{
			libraryConfigFieldTracingEnabled:                 supportedField("DD_TRACING_ENABLED"),
			libraryConfigFieldLogInjection:                   supportedField("DD_LOGS_INJECTION"),
			libraryConfigFieldHealthMetrics:                  unsupportedField(),
			libraryConfigFieldRuntimeMetrics:                 supportedField("DD_RUNTIME_METRICS_ENABLED"),
			libraryConfigFieldTracingSamplingRate:            supportedField("DD_TRACE_SAMPLE_RATE"),
			libraryConfigFieldTracingRateLimit:               supportedField("DD_TRACE_RATE_LIMIT"),
			libraryConfigFieldTracingTags:                    supportedField("DD_TAGS"),
			libraryConfigFieldTracingServiceMapping:          supportedField("DD_SERVICE_MAPPING"),
			libraryConfigFieldTracingAgentTimeout:            unsupportedField(),
			libraryConfigFieldTracingHeaderTags:              unsupportedField(),
			libraryConfigFieldTracingPartialFlushMinSpans:    supportedField("DD_TRACE_PARTIAL_FLUSH_MIN_SPANS"),
			libraryConfigFieldTracingDebug:                   supportedField("DD_TRACE_DEBUG"),
			libraryConfigFieldTracingLogLevel:                supportedField("DD_TRACE_LOG_LEVEL"),
			libraryConfigFieldTracingMethods:                 unsupportedField(),
			libraryConfigFieldTracingPropagationStyleInject:  unsupportedField(),
			libraryConfigFieldTracingPropagationStyleExtract: unsupportedField(),
		},
	}
}

type Java struct {
	logger *zap.Logger
	ic     InjectConfig
}

func (j Java) Version() string {
	return versionForInstallationLocation(j, j.logger)
}

func (Java) Name() string {
	return "jvm"
}

func (j Java) Match(_ ConfigProps, pi ProcessInfo) bool {
	name := filepath.Base(pi.FileName)
	for _, x := range []string{"java", "mvn"} {
		if name == x {
			return true
		}
	}
	return false
}

var applicationServerJars = map[string]bool{
	"jboss-modules.jar": true,
}

var applicationServerClassNames = map[string]bool{
	"org.apache.catalina.startup.Bootstrap": true,
	"weblogic.Server":                       true,
	"com.ibm.ws.bootstrap.WSLauncher":       true,
	"org.jboss.as.standalone":               true,
	"org.jboss.as.server":                   true,
}

func (Java) GenerateDDService(args []string, _ []string) bool {
	// look for the -jar argument, see if what follows it ends in an application server jar
	// or look for the class name of an application server
	for i, v := range args {
		if applicationServerClassNames[v] {
			return false
		}
		if strings.HasPrefix(v, "-Ddd.service=") {
			return false
		}
		if v == "-jar" && i+1 < len(args) {
			if key := path.Base(args[i+1]); applicationServerJars[key] {
				return false
			}
		}
	}
	return true
}

func (Java) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreType {
	if isMaven(args) {
		if len(args) < 2 {
			return IgnoreTypeNotService
		}
		switch args[1] {
		case "spring-boot:run":
			return IgnoreTypeNone
		}
		return IgnoreTypeNotService
	}

	ignoreArgs := map[string]bool{
		"-version":     true,
		"-Xshare:dump": true,
		"/usr/share/ca-certificates-java/ca-certificates-java.jar": true,
	}

	//Check simple args on builtIn list.
	for _, v := range args {
		if ignoreArgs[v] {
			return IgnoreTypeBuiltinArg
		}
		// don't instrument if javaagent is already there on the command line
		if strings.HasPrefix(v, "-javaagent:") && strings.Contains(v, datadogJavaAgent) {
			return IgnoreTypeAlreadyInstrumented
		}
	}
	// also don't instrument if the javaagent is there in the environment variable JAVA_TOOL_OPTIONS and friends
	toolOptionEnvs := map[string]bool{
		// These are the environment variables that are used to pass options to the JVM
		"JAVA_TOOL_OPTIONS": true,
		"_JAVA_OPTIONS":     true,
		"JDK_JAVA_OPTIONS":  true,
		// I'm pretty sure these won't be necessary, as they should be parsed before the JVM sees them
		// but there's no harm in including them
		"JAVA_OPTIONS":  true,
		"CATALINA_OPTS": true,
		"JDPA_OPTS":     true,
	}
	for _, v := range envs {
		name, val, _ := strings.Cut(v, "=")
		if toolOptionEnvs[name] {
			if strings.Contains(val, "-javaagent:") && strings.Contains(val, datadogJavaAgent) {
				return IgnoreTypeAlreadyInstrumented
			}
		}
	}

	return IgnoreUserArgs(args, ignoredArguments.Java)
}

// resolveAndCheckUpdaterSymLink resolves the symlink and checks if a given file (relative) in the package exists
func resolveAndCheckUpdaterSymLink(path string, pkgFile string) (string, error) {
	if _, err := os.Stat(path); err != nil {
		return "", err
	}
	resolvedPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	// TODO: we need a lock file to ensure that the updater does not GC the package
	//       after we find it (and before the application ends up using it)
	_, err = os.Stat(resolvedPath)
	if err != nil {
		return "", nil
	}

	_, err = os.Stat(filepath.Join(resolvedPath, pkgFile))
	if err != nil {
		return "", nil
	}
	return resolvedPath, nil
}

func findUpdaterInstallationLocation(installerBasePath string, pkgName string, pkgFile string) (string, error) {
	baseLoc := filepath.Join(installerBasePath, pkgName)
	expLnPath := filepath.Join(baseLoc, "experiment")
	expPath, err := resolveAndCheckUpdaterSymLink(expLnPath, pkgFile)
	if err != nil {
		stableLnPath := filepath.Join(baseLoc, "stable")
		stablePath, err := resolveAndCheckUpdaterSymLink(stableLnPath, pkgFile)
		if err != nil {
			return "", err
		}
		return stablePath, nil
	}
	return expPath, nil
}

const datadogJavaAgent = "dd-java-agent.jar"

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (j Java) InstallationLocation() string {
	return j.ic.findInstallationLocation(
		j.logger,
		"datadog-apm-library-java", datadogJavaAgent,
		"java",
	)
}

func (j Java) LanguageSupport(pi ProcessInfo) ([]string, error) {
	return mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name: "JAVA_TOOL_OPTIONS",
			// having dd_crash_uploader.sh in path argument of -XX:OnError will trigger the automatic generation of the crash upload script
			// having dd_ome_notifier.sh in path argument of -XX:OnOutOfMemory error will trigger generation of OOME notifier script
			Val:    fmt.Sprintf("-javaagent:%s -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %%p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %%p\"", filepath.Join(j.InstallationLocation(), datadogJavaAgent)),
			Sep:    " ",
			MaxLen: 1024,
		},
	})
}

func isMaven(args []string) bool {
	if len(args) < 1 {
		return false
	}
	base := filepath.Base(args[0])
	return base == "mvn"
}

func (Java) LibraryConfigurationSupport() LibraryConfigurationSupport {
	return LibraryConfigurationSupport{
		UseAdditionalEnvironmentVariables: true,
		Fields: LibraryConfigurationSupportFields{
			libraryConfigFieldTracingEnabled:                 supportedField("DD_TRACE_ENABLED"),
			libraryConfigFieldLogInjection:                   supportedField("DD_LOGS_INJECTION"),
			libraryConfigFieldHealthMetrics:                  supportedField("DD_TRACE_HEALTH_METRICS_ENABLED"),
			libraryConfigFieldRuntimeMetrics:                 unsupportedField(),
			libraryConfigFieldTracingSamplingRate:            supportedField("DD_TRACE_SAMPLE_RATE"),
			libraryConfigFieldTracingRateLimit:               unsupportedField(),
			libraryConfigFieldTracingTags:                    supportedField("DD_TAGS"),
			libraryConfigFieldTracingServiceMapping:          supportedField("DD_SERVICE_MAPPING"),
			libraryConfigFieldTracingAgentTimeout:            supportedField("DD_TRACE_AGENT_TIMEOUT"),
			libraryConfigFieldTracingHeaderTags:              supportedField("DD_TRACE_HEADER_TAGS"),
			libraryConfigFieldTracingPartialFlushMinSpans:    supportedField("DD_TRACE_PARTIAL_FLUSH_MIN_SPANS"),
			libraryConfigFieldTracingDebug:                   unsupportedField(),
			libraryConfigFieldTracingMethods:                 supportedField("DD_TRACE_METHODS"),
			libraryConfigFieldTracingPropagationStyleInject:  unsupportedField(),
			libraryConfigFieldTracingPropagationStyleExtract: unsupportedField(),
			libraryConfigFieldTracingLogLevel:                unsupportedField(),
		},
	}
}

type BuildPackJava struct {
	Java
}

func (BuildPackJava) Match(props ConfigProps, _ ProcessInfo) bool {
	if buildPackInfo, ok := props.ContainerProps.Labels["io.buildpacks.build.metadata"]; ok {
		//scan the json to see if it's java
		val, err := fastjson.Parse(buildPackInfo)
		if err != nil {
			return false
		}
		procs := val.GetArray("processes")
		for _, v := range procs {
			cmd := v.GetStringBytes("command")
			if string(cmd) == "java" {
				return true
			}
		}
	}
	return false
}

// Names returns a slice of the names of the launching process
func (BuildPackJava) Names() []string {
	return []string{"buildpackjava"}
}

func (j BuildPackJava) LanguageSupport(_ ProcessInfo) ([]string, error) {
	return []string{
		// having dd_crash_uploader.sh in path argument of -XX:OnError will trigger the automatic generation of the crash upload script
		// having dd_ome_notifier.sh in path argument of -XX:OnOutOfMemory error will trigger generation of OOME notifier script
		fmt.Sprintf("JAVA_TOOL_OPTIONS=-javaagent:%s -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %%p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %%p\"", filepath.Join(j.InstallationLocation(), datadogJavaAgent)),
	}, nil
}

type PythonScript struct {
	Python
}

func (PythonScript) Match(_ ConfigProps, pi ProcessInfo) bool {
	f, found := pi.FileReader()
	if !found {
		return false
	}
	defer f.Close()
	return hasScript(f, "python")
}

func hasScript(r io.Reader, name string) bool {
	buf := make([]byte, 512)
	i, err := r.Read(buf)
	buf = buf[:i]
	if err != nil && !errors.Is(err, io.EOF) {
		return false
	}
	if !bytes.HasPrefix(buf, []byte{'#', '!'}) {
		return false
	}
	// clamp to first line
	pos := bytes.IndexByte(buf, '\n')
	if pos != -1 {
		buf = buf[:pos]
	}
	return bytes.Contains(buf, []byte(name))
}

type Ruby struct {
	logger *zap.Logger
	ic     InjectConfig
}

func (r Ruby) Version() string {
	return versionForInstallationLocation(r, r.logger)
}

func (Ruby) Name() string {
	return "ruby"
}

func (r Ruby) Match(_ ConfigProps, pi ProcessInfo) bool {
	baseName := filepath.Base(pi.FileName)
	if strings.HasPrefix(baseName, "ruby") {
		suffix := baseName[4:]
		return validVersion(suffix)
	}
	return false
}

func (Ruby) GenerateDDService([]string, []string) bool {
	return true
}

func (Ruby) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreType {
	return IgnoreUserArgs(args, ignoredArguments.Ruby)
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (r Ruby) InstallationLocation() string {
	return r.ic.findInstallationLocation(
		r.logger,
		"datadog-apm-library-ruby", "host_inject.rb",
		"ruby",
	)
}

// LanguageSupport sets up the environment to make the datadog ruby library available
func (r Ruby) LanguageSupport(pi ProcessInfo) ([]string, error) {
	/*
		GEM_PATH isn't set here. Instead, it's set in the host_inject.rb file. The following lines should be present:
			Gem.paths = {
			  'GEM_PATH' => "/opt/datadog/apm/library/ruby:/opt/datadog/apm/library/ruby/#{RUBY_VERSION.split('.')[0..1].join('.')}:#{ENV['GEM_PATH']}"
			}

			ENV['GEM_PATH']=Gem.path.join(":")
	*/

	var (
		path              string
		found             bool
		possibleLocations = []string{"auto_inject", "host_inject"}
	)

	rootDir := r.InstallationLocation()
	for _, fileName := range possibleLocations {
		path = filepath.Join(rootDir, fileName)
		if pi.FileExists(path + ".rb") {
			found = true
			break
		}
	}

	if !found {
		return nil, fmt.Errorf(
			"could not find ruby inject file checked=[%v] in root=%s",
			possibleLocations,
			rootDir,
		)
	}

	return mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name: "RUBYOPT",
			Val:  "-r" + path,
			Sep:  " ",
		},
	})
}

func (Ruby) LibraryConfigurationSupport() LibraryConfigurationSupport {
	return LibraryConfigurationSupport{
		UseAdditionalEnvironmentVariables: true,
		Fields: LibraryConfigurationSupportFields{
			libraryConfigFieldTracingEnabled:                 supportedField("DD_TRACE_ENABLED"),
			libraryConfigFieldLogInjection:                   supportedField("DD_LOGS_INJECTION"),
			libraryConfigFieldRuntimeMetrics:                 supportedField("DD_RUNTIME_METRICS_ENABLED"), // beta
			libraryConfigFieldTracingSamplingRate:            supportedField("DD_TRACE_SAMPLE_RATE"),
			libraryConfigFieldTracingRateLimit:               supportedField("DD_TRACE_RATE_LIMIT"),
			libraryConfigFieldTracingTags:                    supportedField("DD_TAGS"),
			libraryConfigFieldTracingAgentTimeout:            supportedField("DD_TRACE_TIMEOUT_SECONDS"), // copied from PYTHON
			libraryConfigFieldTracingServiceMapping:          supportedField("DD_SERVICE_MAPPING"),
			libraryConfigFieldTracingHeaderTags:              supportedField("DD_TRACE_HEADER_TAGS"),
			libraryConfigFieldTracingPartialFlushMinSpans:    supportedField("DD_TRACE_PARTIAL_FLUSH_MIN_SPANS"),
			libraryConfigFieldTracingDebug:                   supportedField("DD_TRACE_DEBUG"),
			libraryConfigFieldTracingPropagationStyleInject:  supportedField("DD_TRACE_PROPAGATION_STYLE_INJECT"),  // copied from PYTHON
			libraryConfigFieldTracingPropagationStyleExtract: supportedField("DD_TRACE_PROPAGATION_STYLE_EXTRACT"), // copied from PYTHON
			libraryConfigFieldHealthMetrics:                  unsupportedField(),
			libraryConfigFieldTracingLogLevel:                unsupportedField(),
			libraryConfigFieldTracingMethods:                 unsupportedField(),
		},
	}
}

type RubyScript struct {
	Ruby
}

func (RubyScript) Match(_ ConfigProps, pi ProcessInfo) bool {
	f, found := pi.FileReader()
	if !found {
		return false
	}
	defer f.Close()
	return hasScript(f, "ruby")
}

type DotNetBinary struct {
	DotNet
}

func (DotNetBinary) Match(_ ConfigProps, pi ProcessInfo) bool {
	f, found := pi.FileReader()
	if !found {
		return false
	}
	defer f.Close()
	// scan the binary to see if it's a .net binary
	// as far as I know, all .net binaries have the string "DOTNET_ROOT" in them
	offset, err := reader.Index(f, "DOTNET_ROOT")
	return offset > -1 && err == nil
}

type PHP struct {
	logger *zap.Logger
	ic     InjectConfig
}

func (p PHP) Version() string {
	return versionForInstallationLocation(p, p.logger)
}

func (PHP) Name() string {
	return "php"
}

func (p PHP) Match(_ ConfigProps, pi ProcessInfo) bool {
	baseName := filepath.Base(pi.FileName)
	for _, s := range []string{"apache", "apache2", "httpd", "frankenphp"} {
		if s == baseName {
			return true
		}
	}
	return strings.HasPrefix(baseName, "php")
}

func (PHP) GenerateDDService([]string, []string) bool {
	return true
}

func (PHP) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreType {
	return IgnoreUserArgs(args, ignoredArguments.PHP)
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (p PHP) InstallationLocation() string {
	return p.ic.findInstallationLocation(
		p.logger,
		"datadog-apm-library-php", "version",
		"php",
	)
}

func (p PHP) LanguageSupport(pi ProcessInfo) ([]string, error) {
	pkgRoot := p.InstallationLocation()
	iniScanDirSeparator := ":"
	iniScanDirPath := pkgRoot

	if runtime.GOOS == "windows" {
		iniScanDirSeparator = ";"
	} else if runtime.GOOS == "linux" {
		if pi.Libc.IsMusl() {
			iniScanDirPath += "/linux-musl"
		} else if pi.Libc.IsGlibc() && pi.Libc.AtLeastVersion("2.17") {
			iniScanDirPath += "/linux-gnu"
		} else {
			return nil, fmt.Errorf("PHP support requires musl or glibc >= 2.17. Got %s", string(pi.Libc))
		}
	}

	iniScanDirPath += "/loader"

	return mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name: "PHP_INI_SCAN_DIR",
			Val:  iniScanDirSeparator + iniScanDirPath,
		},
		{
			Name:    "DD_LOADER_PACKAGE_PATH",
			Val:     pkgRoot,
			Replace: true,
		},
	})
}

func (PHP) LibraryConfigurationSupport() LibraryConfigurationSupport {
	return LibraryConfigurationSupport{
		UseAdditionalEnvironmentVariables: true,
		Fields: LibraryConfigurationSupportFields{
			libraryConfigFieldTracingEnabled:                 supportedField("DD_TRACE_ENABLED"),
			libraryConfigFieldTracingDebug:                   supportedField("DD_TRACE_DEBUG"),
			libraryConfigFieldTracingLogLevel:                supportedField("DD_TRACE_LOG_LEVEL"),
			libraryConfigFieldTracingSamplingRate:            supportedField("DD_TRACE_SAMPLE_RATE"),
			libraryConfigFieldLogInjection:                   supportedField("DD_LOGS_INJECTION"),
			libraryConfigFieldTracingRateLimit:               supportedField("DD_TRACE_RATE_LIMIT"),
			libraryConfigFieldTracingTags:                    supportedField("DD_TAGS"),
			libraryConfigFieldTracingPropagationStyleInject:  supportedField("DD_PROPAGATION_STYLE_INJECT"),
			libraryConfigFieldTracingPropagationStyleExtract: supportedField("DD_PROPAGATION_STYLE_EXTRACT"),
			libraryConfigFieldHealthMetrics:                  unsupportedField(),
			libraryConfigFieldRuntimeMetrics:                 unsupportedField(),
			libraryConfigFieldTracingServiceMapping:          unsupportedField(),
			libraryConfigFieldTracingAgentTimeout:            unsupportedField(),
			libraryConfigFieldTracingHeaderTags:              unsupportedField(),
			libraryConfigFieldTracingPartialFlushMinSpans:    unsupportedField(),
			libraryConfigFieldTracingMethods:                 unsupportedField(),
		},
	}
}

type PHPScript struct {
	PHP
}

func (PHPScript) Match(_ ConfigProps, pi ProcessInfo) bool {
	f, found := pi.FileReader()
	if !found {
		return false
	}
	defer f.Close()
	return hasScript(f, "php")
}

type hasInstallationLocation interface {
	InstallationLocation() string
}

func versionForInstallationLocation(i hasInstallationLocation, logger *zap.Logger) string {
	fileName := filepath.Join(i.InstallationLocation(), "version")
	data, err := os.ReadFile(fileName)
	if err != nil {
		logger.Debug("error reading version file", zap.String("file", fileName), zap.Error(err))
		return ""
	}

	return string(data)
}

type NGINX struct {
	logger *zap.Logger
	ic     InjectConfig
}

func (p NGINX) Version() string {
  return versionForInstallationLocation(p, p.logger)
}

func (NGINX) Name() string {
	return "nginx"
}

func (p NGINX) Match(_ ConfigProps, pi ProcessInfo) bool {
	baseName := filepath.Base(pi.FileName)
	for _, s := range []string{"nginx"} {
		if s == baseName {
			return true
		}
	}
	return strings.HasPrefix(baseName, "nginx")
}

func (NGINX) GenerateDDService([]string, []string) bool {
	return false
}

func (NGINX) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreType {
	return IgnoreUserArgs(args, ignoredArguments.PHP)
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (p NGINX) InstallationLocation() string {
	return p.ic.findInstallationLocation(
		p.logger,
		"datadog-apm-library-php", "version",
		"nginx",
	)
}

func (p NGINX) LanguageSupport(pi ProcessInfo) ([]string, error) {
	return mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name: "NGINX_LIB",
			Val:  "TBD",
		},
	})
}

func (NGINX) LibraryConfigurationSupport() LibraryConfigurationSupport {
	return LibraryConfigurationSupport{
		UseAdditionalEnvironmentVariables: true,
		Fields: LibraryConfigurationSupportFields{
			libraryConfigFieldTracingEnabled:                 supportedField("DD_TRACE_ENABLED"),
			libraryConfigFieldTracingDebug:                   supportedField("DD_TRACE_DEBUG"),
			libraryConfigFieldTracingLogLevel:                supportedField("DD_TRACE_LOG_LEVEL"),
			libraryConfigFieldTracingSamplingRate:            supportedField("DD_TRACE_SAMPLE_RATE"),
			libraryConfigFieldTracingRateLimit:               supportedField("DD_TRACE_RATE_LIMIT"),
			libraryConfigFieldTracingTags:                    supportedField("DD_TAGS"),
			libraryConfigFieldTracingPropagationStyleInject:  supportedField("DD_PROPAGATION_STYLE_INJECT"),
			libraryConfigFieldTracingPropagationStyleExtract: supportedField("DD_PROPAGATION_STYLE_EXTRACT"),
			libraryConfigFieldLogInjection:                   unsupportedField(),
			libraryConfigFieldHealthMetrics:                  unsupportedField(),
			libraryConfigFieldRuntimeMetrics:                 unsupportedField(),
			libraryConfigFieldTracingServiceMapping:          unsupportedField(),
			libraryConfigFieldTracingAgentTimeout:            unsupportedField(),
			libraryConfigFieldTracingHeaderTags:              unsupportedField(),
			libraryConfigFieldTracingPartialFlushMinSpans:    unsupportedField(),
			libraryConfigFieldTracingMethods:                 unsupportedField(),
		},
	}
}

