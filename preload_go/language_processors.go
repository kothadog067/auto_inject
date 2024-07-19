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

	"go.uber.org/zap"

	"github.com/datadog/preload_go/reader"

	"github.com/valyala/fastjson"
)

func checkAddVal[T int | string | bool](s []string, key string, value *T) []string {
	if value != nil {
		s = append(s, fmt.Sprintf("%s=%v", key, *value))
	}
	return s
}

func checkAddFloat(s []string, key string, value *float64) []string {
	if value != nil {
		s = append(s, fmt.Sprintf("%s=%.2f", key, *value))
	}
	return s
}

func checkAddStringSlice(s []string, key string, value []string, sep string) []string {
	if value != nil {
		s = append(s, fmt.Sprintf("%s=%s", key, strings.Join(value, sep)))
	}
	return s
}

func mergeEnvVar(env string, val string, sep string, maxlen int) (string, error) {
	name, oldVal, _ := strings.Cut(env, "=")
	if name == "" {
		return env, nil
	}
	if maxlen > 0 && len(oldVal)+len(sep)+len(val) > maxlen {
		return "", fmt.Errorf("env var %s is too long to merge", name)
	}
	newValue := fmt.Sprintf("%s%s%s", oldVal, sep, val)
	return fmt.Sprintf("%s=%s", name, newValue), nil
}

type envValMerge struct {
	Name, Val, Sep string
	// if true, replace the value entirely if it already exists, rather than merging
	Replace bool
	MaxLen  int
}

func mergedEnvVars(envs []string, toMerge []envValMerge) ([]string, error) {
	mergedEnvs := make([]string, 0, len(toMerge))
	for _, v := range toMerge {
		found := false
		for _, env := range envs {
			if !v.Replace && strings.HasPrefix(env, v.Name+"=") {
				m, err := mergeEnvVar(env, v.Val, v.Sep, v.MaxLen)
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
	fileName := filepath.Join(d.InstallationLocation(), "version")
	data, err := os.ReadFile(fileName)
	if err != nil {
		d.logger.Debug("error reading version file", zap.String("file", fileName), zap.Error(err))
		return ""
	}
	return string(data)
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

func (DotNet) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreReason {
	// if it's just the word `dotnet` by itself, don't instrument
	if len(args) == 1 && args[0] == "dotnet" {
		return IgnoreReasonBuiltin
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
		return IgnoreReasonAlreadyInstrumented
	}

	if len(args) > 1 {
		// Ignore only if the first arg match with the ignore list
		if ignoreArgs[args[1]] {
			return IgnoreReasonBuiltin
		}
		// Check to see if there's a DLL on the command line that contain the string Datadog.Trace.ClrProfiler.Native
		// If so, it's already instrumented with Datadog, ignore the process
		for _, v := range args[1:] {
			if strings.HasSuffix(v, ".dll") {
				if f, ok := findFile(v); ok {
					defer f.Close()
					offset, err := reader.Index(f, datadogDotNetInstrumented)
					if offset != -1 && err == nil {
						return IgnoreReasonAlreadyInstrumented
					}
				}
			}
		}
	}
	// does the binary contain the string Datadog.Trace.ClrProfiler.Native (this should cover all single-file deployments)
	// if so, it's already instrumented with Datadog, ignore the process
	if f, ok := findFile(args[0]); ok {
		defer f.Close()
		offset, err := reader.Index(f, datadogDotNetInstrumented)
		if offset != -1 && err == nil {
			return IgnoreReasonAlreadyInstrumented
		}
	}

	// check if there's a .dll in the directory with the same name as the binary used to launch it
	// if so, check if it has the Datadog.Trace.ClrProfiler.Native string
	// if so, it's already instrumented with Datadog, ignore the process
	if f, ok := findFile(args[0] + ".dll"); ok {
		defer f.Close()
		offset, err := reader.Index(f, datadogDotNetInstrumented)
		if offset != -1 && err == nil {
			return IgnoreReasonAlreadyInstrumented
		}
	}

	// does the application folder contain the file Datadog.Trace.dll (this should cover "classic" deployments)
	// if so, it's already instrumented with Datadog, ignore the process
	if f, ok := findFile("Datadog.Trace.dll"); ok {
		f.Close()
		return IgnoreReasonAlreadyInstrumented
	}

	if IgnoreUserArgs(args, ignoredArguments.DotNet) {
		return IgnoreReasonUserArg
	}
	return IgnoreReasonNone
}

const dotnetSO = "Datadog.Trace.ClrProfiler.Native.so"

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (d DotNet) InstallationLocation() string {
	updaterPath, err := findUpdaterInstallationLocation(d.ic.InstallerPackagePath, "datadog-apm-library-dotnet", dotnetSO)
	if err != nil {
		if !os.IsNotExist(err) {
			d.logger.Debug("unable to evaluate oci path", zap.Error(err))
		}
		path := filepath.Join(d.ic.DebRpmPackagePath, "dotnet")
		d.logger.Debug("using deb/rpm path", zap.String("path", path))
		return path
	}
	path := updaterPath
	d.logger.Debug("using oci path", zap.String("path", path))
	return path
}

func (d DotNet) LanguageSupport(_ ProcessInfo) ([]string, error) {
	return []string{
		"DD_DOTNET_TRACER_HOME=" + d.InstallationLocation(),
		"CORECLR_ENABLE_PROFILING=1",
		"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
		"CORECLR_PROFILER_PATH=" + filepath.Join(d.InstallationLocation(), dotnetSO),
	}, nil
}

func (DotNet) Configuration(config LibraryConfig) []string {
	var outEnv []string

	outEnv = checkAddVal(outEnv, "DD_TRACE_ENABLED", config.Tracing)
	outEnv = checkAddVal(outEnv, "DD_LOGS_INJECTION", config.LogInjection)
	// config.HealthMetrics not supported in .net
	outEnv = checkAddVal(outEnv, "DD_RUNTIME_METRICS_ENABLED", config.RuntimeMetrics)

	outEnv = checkAddFloat(outEnv, "DD_TRACE_SAMPLE_RATE", config.TracingSamplingRate)
	outEnv = checkAddVal(outEnv, "DD_TRACE_RATE_LIMIT", config.TracingRateLimit)

	outEnv = checkAddStringSlice(outEnv, "DD_TAGS", config.TracingTags, ",")

	if config.TracingServiceMapping != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_TRACE_SERVICE_MAPPING=%s", buildTraceServiceMapping(config.TracingServiceMapping)))
	}

	// config.TracingAgentTimeout not supported in .net

	if config.TracingHeaderTags != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_TRACE_HEADER_TAGS=%s", buildTraceHeaderTags(config.TracingHeaderTags)))
	}

	outEnv = checkAddVal(outEnv, "DD_TRACE_PARTIAL_FLUSH_MIN_SPANS", config.TracingPartialFlushMinSpans)
	outEnv = checkAddVal(outEnv, "DD_TRACE_DEBUG", config.TracingDebug)

	// config.TracingLogLevel not supported in .net

	outEnv = checkAddStringSlice(outEnv, "DD_TRACE_METHODS", config.TracingMethods, ";")
	outEnv = checkAddStringSlice(outEnv, "DD_PROPAGATION_STYLE_INJECT", config.TracingPropagationStyleInject, ",")
	outEnv = checkAddStringSlice(outEnv, "DD_PROPAGATION_STYLE_EXTRACT", config.TracingPropagationStyleExtract, ",")

	if config.AdditionalEnvironmentVariables != nil {
		for _, v := range config.AdditionalEnvironmentVariables {
			outEnv = append(outEnv, fmt.Sprintf("%s=%s", v.Key, v.Value))
		}
	}

	return outEnv
}

func buildTraceHeaderTags(entries []TracingHeaderTagEntry) string {
	temp := make([]string, 0, len(entries))
	for _, v := range entries {
		temp = append(temp, fmt.Sprintf("%s:%s", v.Header, v.TagName))
	}
	return strings.Join(temp, ", ")
}

func buildTraceServiceMapping(entries []TracingServiceMapEntry) string {
	temp := make([]string, 0, len(entries))
	for _, v := range entries {
		temp = append(temp, fmt.Sprintf("%s:%s", v.FromKey, v.ToName))
	}
	return strings.Join(temp, ", ")
}

// IgnoreUserArgs is a common function to check if the command args match with the ignored args
// Simple example, we can set the parameter "-Dparam=1", and if we find this parameter as the command args, we won't inject the library.
func IgnoreUserArgs(args []string, ignoredUserArgs []string) bool {

	if len(ignoredUserArgs) == 0 {
		return false
	}

	argMap := map[string]bool{}
	for _, v := range args {
		argMap[v] = true
	}
	for _, v := range ignoredUserArgs {
		if argMap[v] {
			return true
		}
	}

	return false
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
	fileName := filepath.Join(p.InstallationLocation(), "version")
	data, err := os.ReadFile(fileName)
	if err != nil {
		p.logger.Debug("error reading version file", zap.String("file", fileName), zap.Error(err))
		return ""
	}
	return string(data)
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

func (Python) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreReason {
	// check the command line for .py, see if it contains AnsiballZ
	for _, v := range args {
		if strings.HasSuffix(v, ".py") && strings.Contains(v, "AnsiballZ") {
			return IgnoreReasonBuiltin
		}
	}
	if IgnoreUserArgs(args, ignoredArguments.Python) {
		return IgnoreReasonUserArg
	}
	return IgnoreReasonNone
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (p Python) InstallationLocation() string {
	// Check if updater path exists, use that if possible
	updaterPath, err := findUpdaterInstallationLocation(p.ic.InstallerPackagePath, "datadog-apm-library-python", "version")
	if err != nil {
		if !os.IsNotExist(err) {
			p.logger.Debug("unable to evaluate oci path", zap.Error(err))
		}
		path := filepath.Join(p.ic.DebRpmPackagePath, "python")
		p.logger.Debug("using deb/rpm path", zap.String("path", path))
		return path
	}
	p.logger.Debug("using updater path", zap.String("path", updaterPath))
	return updaterPath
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

func (Python) Configuration(config LibraryConfig) []string {
	var outEnv []string

	outEnv = checkAddVal(outEnv, "DD_TRACE_ENABLED", config.Tracing)
	outEnv = checkAddVal(outEnv, "DD_LOGS_INJECTION", config.LogInjection)
	// note: this feature is still in beta (not documented in Python)
	outEnv = checkAddVal(outEnv, "DD_RUNTIME_METRICS_ENABLED", config.RuntimeMetrics)
	outEnv = checkAddFloat(outEnv, "DD_TRACE_SAMPLE_RATE", config.TracingSamplingRate)
	outEnv = checkAddVal(outEnv, "DD_TRACE_RATE_LIMIT", config.TracingRateLimit)
	outEnv = checkAddStringSlice(outEnv, "DD_TAGS", config.TracingTags, ",")
	// note: python uses _SECONDS (contrary to other libraries)
	outEnv = checkAddVal(outEnv, "DD_TRACE_AGENT_TIMEOUT_SECONDS", config.TracingAgentTimeout)
	if config.TracingServiceMapping != nil {
		// python uses DD_SERVICE_MAPPING, not DD_TRACE_SERVICE_MAPPING
		outEnv = append(outEnv, fmt.Sprintf("DD_SERVICE_MAPPING=%s", buildTraceServiceMapping(config.TracingServiceMapping)))
	}
	if config.TracingHeaderTags != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_TRACE_HEADER_TAGS=%s", buildTraceHeaderTags(config.TracingHeaderTags)))
	}
	outEnv = checkAddVal(outEnv, "DD_TRACE_PARTIAL_FLUSH_MIN_SPANS", config.TracingPartialFlushMinSpans)
	outEnv = checkAddVal(outEnv, "DD_TRACE_DEBUG", config.TracingDebug)
	// python uses DD_TRACE_* for these
	outEnv = checkAddStringSlice(outEnv, "DD_TRACE_PROPAGATION_STYLE_INJECT", config.TracingPropagationStyleInject, ",")
	outEnv = checkAddStringSlice(outEnv, "DD_TRACE_PROPAGATION_STYLE_EXTRACT", config.TracingPropagationStyleExtract, ",")

	if config.AdditionalEnvironmentVariables != nil {
		for _, v := range config.AdditionalEnvironmentVariables {
			outEnv = append(outEnv, fmt.Sprintf("%s=%s", v.Key, v.Value))
		}
	}

	return outEnv
}

type Node struct {
	logger *zap.Logger
	ic     InjectConfig
}

func (n Node) Version() string {
	fileName := filepath.Join(n.InstallationLocation(), "version")
	data, err := os.ReadFile(fileName)
	if err != nil {
		n.logger.Debug("error reading version file", zap.String("file", fileName), zap.Error(err))
		return ""
	}
	return string(data)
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

func (n Node) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreReason {
	// first check if we should ignore based on args
	if IgnoreUserArgs(args, ignoredArguments.Node) {
		return IgnoreReasonUserArg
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
		return IgnoreReasonNone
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
			return IgnoreReasonAlreadyInstrumented
		}
		// intentionally ignoring error here
		_ = f.Close()
		return IgnoreReasonNone
	}

	return IgnoreReasonNone
}

const nodeInitJS = "/node_modules/dd-trace/init.js"

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (n Node) InstallationLocation() string {
	updaterPath, err := findUpdaterInstallationLocation(n.ic.InstallerPackagePath, "datadog-apm-library-js", nodeInitJS)
	if err != nil {
		if !os.IsNotExist(err) {
			n.logger.Debug("unable to evaluate oci path", zap.Error(err))
		}
		path := filepath.Join(n.ic.DebRpmPackagePath, "nodejs")
		n.logger.Debug("using deb/rpm path", zap.String("path", path))
		return path
	}
	path := updaterPath
	n.logger.Debug("using oci path", zap.String("path", path))
	return path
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

func (Node) Configuration(config LibraryConfig) []string {
	var outEnv []string

	//if config.ProfilingEnabled {
	//	outEnv = append(outEnv, "DD_PROFILING_ENABLED=true")
	//}

	outEnv = checkAddVal(outEnv, "DD_TRACING_ENABLED", config.Tracing)
	outEnv = checkAddVal(outEnv, "DD_LOGS_INJECTION", config.LogInjection)
	// config.HealthMetrics not supported in node.js
	outEnv = checkAddVal(outEnv, "DD_RUNTIME_METRICS_ENABLED", config.RuntimeMetrics)
	outEnv = checkAddFloat(outEnv, "DD_TRACE_SAMPLE_RATE", config.TracingSamplingRate)
	outEnv = checkAddVal(outEnv, "DD_TRACE_RATE_LIMIT", config.TracingRateLimit)

	outEnv = checkAddStringSlice(outEnv, "DD_TAGS", config.TracingTags, ",")

	if config.TracingServiceMapping != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_SERVICE_MAPPING=%s", buildTraceServiceMapping(config.TracingServiceMapping)))
	}

	// config.TracingAgentTimeout not supported in node.js
	// config.TracingHeaderTags not supported in node.js

	outEnv = checkAddVal(outEnv, "DD_TRACE_PARTIAL_FLUSH_MIN_SPANS", config.TracingPartialFlushMinSpans)
	outEnv = checkAddVal(outEnv, "DD_TRACE_DEBUG", config.TracingDebug)
	outEnv = checkAddVal(outEnv, "DD_TRACE_LOG_LEVEL", config.TracingLogLevel)

	// config.TracingMethods not supported in node.js
	// config.TracingPropagationStyleInject not supported in node.js
	// config.TracingPropagationStyleExtract not supported in node.js

	if config.AdditionalEnvironmentVariables != nil {
		for _, v := range config.AdditionalEnvironmentVariables {
			outEnv = append(outEnv, fmt.Sprintf("%s=%s", v.Key, v.Value))
		}
	}

	return outEnv
}

type Java struct {
	logger *zap.Logger
	ic     InjectConfig
}

func (j Java) Version() string {
	fileName := filepath.Join(j.InstallationLocation(), "version")
	data, err := os.ReadFile(fileName)
	if err != nil {
		j.logger.Debug("error reading version file", zap.String("file", fileName), zap.Error(err))
		return ""
	}
	return string(data)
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
	"com.ibm.ws.runtime.WsServer":           true,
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

func (Java) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreReason {
	if isMaven(args) {
		if len(args) < 2 {
			return IgnoreReasonBuiltin
		}
		switch args[1] {
		case "spring-boot:run":
			return IgnoreReasonNone
		}
		return IgnoreReasonBuiltin
	}

	ignoreArgs := map[string]bool{
		"-version":     true,
		"-Xshare:dump": true,
		"/usr/share/ca-certificates-java/ca-certificates-java.jar": true,
	}

	//Check simple args on builtIn list.
	for _, v := range args {
		if ignoreArgs[v] {
			return IgnoreReasonBuiltin
		}
		// don't instrument if javaagent is already there on the command line
		if strings.HasPrefix(v, "-javaagent:") && strings.Contains(v, datadogJavaAgent) {
			return IgnoreReasonAlreadyInstrumented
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
				return IgnoreReasonAlreadyInstrumented
			}
		}
	}

	if IgnoreUserArgs(args, ignoredArguments.Java) {
		return IgnoreReasonUserArg
	}
	return IgnoreReasonNone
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
	expLnPath := filepath.Join(baseLoc, "experimental")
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
	// Check if updater path exists, use that if possible
	updaterPath, err := findUpdaterInstallationLocation(j.ic.InstallerPackagePath, "datadog-apm-library-java", datadogJavaAgent)
	if err != nil {
		if !os.IsNotExist(err) {
			j.logger.Debug("unable to evaluate oci path", zap.Error(err))
		}
		path := filepath.Join(j.ic.DebRpmPackagePath, "java")
		j.logger.Debug("using deb/rpm path", zap.String("path", path))
		return path
	}
	path := updaterPath
	j.logger.Debug("using oci path", zap.String("path", path))
	return path
}

func (j Java) LanguageSupport(pi ProcessInfo) ([]string, error) {
	return mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name:   "JAVA_TOOL_OPTIONS",
			Val:    fmt.Sprintf("-javaagent:%s -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%%p.log", filepath.Join(j.InstallationLocation(), datadogJavaAgent)),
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

func (Java) Configuration(config LibraryConfig) []string {
	var outEnv []string

	//if config.ProfilingEnabled {
	//	outEnv = append(outEnv, "DD_PROFILING_ENABLED=true")
	//}

	outEnv = checkAddVal(outEnv, "DD_TRACE_ENABLED", config.Tracing)
	outEnv = checkAddVal(outEnv, "DD_LOGS_INJECTION", config.LogInjection)
	outEnv = checkAddVal(outEnv, "DD_TRACE_HEALTH_METRICS_ENABLED", config.HealthMetrics)
	// config.RuntimeMetrics not supported in Java

	outEnv = checkAddFloat(outEnv, "DD_TRACE_SAMPLE_RATE", config.TracingSamplingRate)

	// config.TracingRateLimit not supported in Java

	outEnv = checkAddStringSlice(outEnv, "DD_TAGS", config.TracingTags, ",")

	if config.TracingServiceMapping != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_SERVICE_MAPPING=%s", buildTraceServiceMapping(config.TracingServiceMapping)))
	}

	outEnv = checkAddVal(outEnv, "DD_TRACE_AGENT_TIMEOUT", config.TracingAgentTimeout)

	if config.TracingHeaderTags != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_TRACE_HEADER_TAGS=%s", buildTraceHeaderTags(config.TracingHeaderTags)))
	}

	outEnv = checkAddVal(outEnv, "DD_TRACE_PARTIAL_FLUSH_MIN_SPANS", config.TracingPartialFlushMinSpans)

	// config.TracingDebug not supported in Java

	outEnv = checkAddStringSlice(outEnv, "DD_TRACE_METHODS", config.TracingMethods, ";")

	// config.TracingPropagationStyleInject not supported in Java
	// config.TracingPropagationStyleExtract not supported in Java

	if config.AdditionalEnvironmentVariables != nil {
		for _, v := range config.AdditionalEnvironmentVariables {
			outEnv = append(outEnv, fmt.Sprintf("%s=%s", v.Key, v.Value))
		}
	}

	return outEnv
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
		// having dd_crash_uploader.sh in path argument of -XX:OnError will trigger the automatic generation of the upload script
		fmt.Sprintf("JAVA_TOOL_OPTIONS=-javaagent:%s -XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%%p.log", filepath.Join(j.InstallationLocation(), datadogJavaAgent)),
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
	fileName := filepath.Join(r.InstallationLocation(), "version")
	data, err := os.ReadFile(fileName)
	if err != nil {
		r.logger.Debug("error reading version file", zap.String("file", fileName), zap.Error(err))
		return ""
	}
	return string(data)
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

func (Ruby) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreReason {
	if IgnoreUserArgs(args, ignoredArguments.Ruby) {
		return IgnoreReasonUserArg
	}
	return IgnoreReasonNone
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (r Ruby) InstallationLocation() string {
	updaterPath, err := findUpdaterInstallationLocation(r.ic.InstallerPackagePath, "datadog-apm-library-ruby", "host_inject.rb")
	if err != nil {
		if !os.IsNotExist(err) {
			r.logger.Debug("unable to evaluate oci path", zap.Error(err))
		}
		path := filepath.Join(r.ic.DebRpmPackagePath, "ruby")
		r.logger.Debug("using deb/rpm path", zap.String("path", path))
		return path
	}
	r.logger.Debug("using oci path", zap.String("path", updaterPath))
	return updaterPath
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
	return mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name: "RUBYOPT",
			Val:  fmt.Sprintf("-r%s/host_inject", r.InstallationLocation()),
			Sep:  " ",
		},
	})
}

func (Ruby) Configuration(config LibraryConfig) []string {
	var outEnv []string

	outEnv = checkAddVal(outEnv, "DD_TRACE_ENABLED", config.Tracing)
	outEnv = checkAddVal(outEnv, "DD_LOGS_INJECTION", config.LogInjection)
	// note: this feature is still in beta (not documented in Python)
	outEnv = checkAddVal(outEnv, "DD_RUNTIME_METRICS_ENABLED", config.RuntimeMetrics)
	outEnv = checkAddFloat(outEnv, "DD_TRACE_SAMPLE_RATE", config.TracingSamplingRate)
	outEnv = checkAddVal(outEnv, "DD_TRACE_RATE_LIMIT", config.TracingRateLimit)
	outEnv = checkAddStringSlice(outEnv, "DD_TAGS", config.TracingTags, ",")
	// note: python uses _SECONDS (contrary to other libraries)
	outEnv = checkAddVal(outEnv, "DD_TRACE_AGENT_TIMEOUT_SECONDS", config.TracingAgentTimeout)
	if config.TracingServiceMapping != nil {
		// python uses DD_SERVICE_MAPPING, not DD_TRACE_SERVICE_MAPPING
		outEnv = append(outEnv, fmt.Sprintf("DD_SERVICE_MAPPING=%s", buildTraceServiceMapping(config.TracingServiceMapping)))
	}
	if config.TracingHeaderTags != nil {
		outEnv = append(outEnv, fmt.Sprintf("DD_TRACE_HEADER_TAGS=%s", buildTraceHeaderTags(config.TracingHeaderTags)))
	}
	outEnv = checkAddVal(outEnv, "DD_TRACE_PARTIAL_FLUSH_MIN_SPANS", config.TracingPartialFlushMinSpans)
	outEnv = checkAddVal(outEnv, "DD_TRACE_DEBUG", config.TracingDebug)
	// python uses DD_TRACE_* for these
	outEnv = checkAddStringSlice(outEnv, "DD_TRACE_PROPAGATION_STYLE_INJECT", config.TracingPropagationStyleInject, ",")
	outEnv = checkAddStringSlice(outEnv, "DD_TRACE_PROPAGATION_STYLE_EXTRACT", config.TracingPropagationStyleExtract, ",")

	if config.AdditionalEnvironmentVariables != nil {
		for _, v := range config.AdditionalEnvironmentVariables {
			outEnv = append(outEnv, fmt.Sprintf("%s=%s", v.Key, v.Value))
		}
	}

	return outEnv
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
	fileName := filepath.Join(p.InstallationLocation(), "version")
	data, err := os.ReadFile(fileName)
	if err != nil {
		p.logger.Debug("error reading version file", zap.String("file", fileName), zap.Error(err))
		return ""
	}
	return string(data)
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

func (PHP) Ignore(args []string, envs []string, ignoredArguments IgnoredArguments, findFile FileFinder) IgnoreReason {
	if IgnoreUserArgs(args, ignoredArguments.PHP) {
		return IgnoreReasonUserArg
	}
	return IgnoreReasonNone
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (p PHP) InstallationLocation() string {
	updaterPath, err := findUpdaterInstallationLocation(p.ic.InstallerPackagePath, "datadog-apm-library-php", "version")
	if err != nil {
		if !os.IsNotExist(err) {
			p.logger.Debug("unable to evaluate oci path", zap.Error(err))
		}
		path := filepath.Join(p.ic.DebRpmPackagePath, "php")
		p.logger.Debug("using deb/rpm path", zap.String("path", path))
		return path
	}
	p.logger.Debug("using oci path", zap.String("path", updaterPath))
	return updaterPath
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

func (PHP) Configuration(config LibraryConfig) []string {
	var outEnv []string

	outEnv = checkAddVal(outEnv, "DD_TRACE_ENABLED", config.Tracing)
	outEnv = checkAddVal(outEnv, "DD_TRACE_DEBUG", config.TracingDebug)
	outEnv = checkAddVal(outEnv, "DD_TRACE_LOG_LEVEL", config.TracingLogLevel)

	outEnv = checkAddFloat(outEnv, "DD_TRACE_SAMPLE_RATE", config.TracingSamplingRate)
	outEnv = checkAddVal(outEnv, "DD_LOGS_INJECTION", config.LogInjection)
	outEnv = checkAddVal(outEnv, "DD_TRACE_RATE_LIMIT", config.TracingRateLimit)
	outEnv = checkAddStringSlice(outEnv, "DD_TAGS", config.TracingTags, ",")
	outEnv = checkAddStringSlice(outEnv, "DD_TRACE_PROPAGATION_STYLE_INJECT", config.TracingPropagationStyleInject, ",")
	outEnv = checkAddStringSlice(outEnv, "DD_TRACE_PROPAGATION_STYLE_EXTRACT", config.TracingPropagationStyleExtract, ",")

	if config.TracingServiceMapping != nil {
		// PHP uses DD_SERVICE_MAPPING, not DD_TRACE_SERVICE_MAPPING
		outEnv = append(outEnv, fmt.Sprintf("DD_SERVICE_MAPPING=%s", buildTraceServiceMapping(config.TracingServiceMapping)))
	}

	if config.AdditionalEnvironmentVariables != nil {
		for _, v := range config.AdditionalEnvironmentVariables {
			outEnv = append(outEnv, fmt.Sprintf("%s=%s", v.Key, v.Value))
		}
	}

	return outEnv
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
