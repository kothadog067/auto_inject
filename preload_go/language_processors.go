package preload_go

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"

	"github.com/hashicorp/go-version"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/reader"
)

func mergeEnvVar(key, valA, valB string, sep string, maxlen int, prepend bool) (string, error) {
	if maxlen > 0 && len(valA)+len(sep)+len(valB) > maxlen {
		return "", fmt.Errorf("env var %s is too long to merge", key)
	}
	if prepend {
		return strings.Join([]string{valB, valA}, sep), nil
	}
	return strings.Join([]string{valA, valB}, sep), nil
}

type envValMerge struct {
	Name, Val, Sep string
	// if true, replace the value entirely if it already exists, rather than merging
	Prepend bool
	MaxLen  int
}

func mergedEnvVars(envs []string, toMerge []envValMerge) ([]EnvVar, error) {
	mergedEnvs := make([]EnvVar, 0, len(toMerge))
	for _, v := range toMerge {
		prevVal, ok := getEnvVar(v.Name, envs)
		if !ok {
			mergedEnvs = append(mergedEnvs, EnvVar{Key: v.Name, Value: v.Val})
			continue
		}
		mergedVal, err := mergeEnvVar(v.Name, prevVal, v.Val, v.Sep, v.MaxLen, v.Prepend)
		if err != nil {
			return nil, err
		}
		mergedEnvs = append(mergedEnvs, EnvVar{Key: v.Name, Value: mergedVal})
	}
	return mergedEnvs, nil
}

func getEnvVar(key string, envs []string) (string, bool) {
	for _, v := range envs {
		if strings.HasPrefix(v, key+"=") {
			return strings.TrimPrefix(v, key+"="), true
		}
	}
	return "", false
}

type DotNet struct {
	logger *zap.Logger
	ic     InjectConfig

	location *InstallationLocation
}

func (d *DotNet) Version() string {
	return d.InstallationLocation().Version(d.logger)
}

func (DotNet) Name() string {
	return "dotnet"
}

func (d DotNet) Match(exeFile string) bool {
	return filepath.Base(exeFile) == "dotnet"
}

const datadogDotNetInstrumented = "Datadog.Trace.ClrProfiler.Native"

func (d DotNet) Ignore(args []string, envs []string) IgnoreType {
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
				if f, err := os.Open(v); err == nil {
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
		dir := filepath.Dir(args[0])
		// does the application folder contain the file Datadog.Trace.dll (this should cover "classic" deployments)
		// if so, it's already instrumented with Datadog, ignore the process
		if _, err := os.Stat(filepath.Join(dir, "Datadog.Trace.dll")); err == nil {
			return IgnoreTypeAlreadyInstrumented
		}

		// does the binary contain the string Datadog.Trace.ClrProfiler.Native (this should cover all single-file deployments)
		// if so, it's already instrumented with Datadog, ignore the process
		if f, err := os.Open(args[0]); err == nil {
			defer f.Close()
			offset, err := reader.Index(f, datadogDotNetInstrumented)
			if offset != -1 && err == nil {
				return IgnoreTypeAlreadyInstrumented
			}
		}

		// check if there's a .dll in the directory with the same name as the binary used to launch it
		// if so, check if it has the Datadog.Trace.ClrProfiler.Native string
		// if so, it's already instrumented with Datadog, ignore the process
		if f, err := os.Open(args[0] + ".dll"); err == nil {
			defer f.Close()
			offset, err := reader.Index(f, datadogDotNetInstrumented)
			if offset != -1 && err == nil {
				return IgnoreTypeAlreadyInstrumented
			}
		}

	}

	return IgnoreTypeNone
}

const dotnetSO = "Datadog.Trace.ClrProfiler.Native.so"

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (d DotNet) InstallationLocation() *InstallationLocation {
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
		} else if env.Arch == "arm64" {
			// linux-musl-arm64 is only supported in 3.2.0 and later
			if env.LibVersion == "" {
				return true, nil
			} else if pv, err := version.NewVersion(env.LibVersion); err == nil &&
				pv.GreaterThanOrEqual(version.Must(version.NewVersion("3.2.0"))) {
				return true, nil
			}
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

func (d *DotNet) LanguageSupport(pi ProcessInfo) ([]EnvVar, error) {
	libc := "glibc"
	if pi.Libc.IsMusl() {
		libc = "musl"
	}

	// "Fix" for mapping GOARCH to .NET arch
	arch := runtime.GOARCH
	if runtime.GOARCH == "amd64" {
		arch = "x64"
	}

	location := d.InstallationLocation().Get()

	envInfo := DotNetCoreEnvironmentInfo{
		LibVersion:           d.Version(),
		InstallationLocation: location,
		OS:                   runtime.GOOS,
		Libc:                 libc,
		Arch:                 arch}
	coreCLRProfilerPath, err := dotNetCoreCLRProfilerPath(envInfo)
	if err != nil {
		return nil, err
	}

	envVars := []EnvVar{
		{Key: "DD_DOTNET_TRACER_HOME", Value: location},
		{Key: "CORECLR_ENABLE_PROFILING", Value: "1"},
		{Key: "CORECLR_PROFILER", Value: "{846F5F1C-F9AE-4B07-969E-05C26BC060D8}"},
		{Key: "CORECLR_PROFILER_PATH", Value: coreCLRProfilerPath},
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
		return nil, SkipLanguageSupportError{ReasonTag: "env_var_too_long", Reason: err.Error()}
	}

	return append(envVars, merged...), nil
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

	location *InstallationLocation
}

func (p *Python) Version() string {
	return p.InstallationLocation().Version(p.logger)
}

func (Python) Name() string {
	return "python"
}

func (p Python) Match(_ string) bool {
	// match done in C
	return true
}

func (Python) Ignore(args []string, envs []string) IgnoreType {
	// check the command line for .py, see if it contains AnsiballZ
	for _, v := range args {
		if strings.HasSuffix(v, ".py") && strings.Contains(v, "AnsiballZ") {
			return IgnoreTypeNotService
		}
	}
	return IgnoreTypeNone
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (p *Python) InstallationLocation() *InstallationLocation {
	if p.location == nil {
		p.location = p.ic.findInstallationLocation(
			p.logger,
			"datadog-apm-library-python", "version",
			"python",
		)
	}

	return p.location
}

// LanguageSupport sets up the environment to make the datadog python library available
func (p *Python) LanguageSupport(pi ProcessInfo) ([]EnvVar, error) {
	if pi.CmdlineLanguage.Version == nil {
		return nil, SkipLanguageSupportError{ReasonTag: "not_python3", Reason: "not Python 3"}
	}
	if pi.CmdlineLanguage.Version.LessThan(version.Must(version.NewVersion("3.7.0"))) {
		return nil, SkipLanguageSupportError{
			ReasonTag: "python_" + pi.CmdlineLanguage.Version.String(),
			Reason:    fmt.Sprintf("python version %s not supported, must be >= 3.7.0", pi.CmdlineLanguage.Version),
		}
	}

	return mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name: "PYTHONPATH",
			Val:  p.InstallationLocation().Get(),
			Sep:  ":",
		},
	})
}

type Node struct {
	logger *zap.Logger
	ic     InjectConfig

	location *InstallationLocation
}

func (n *Node) Version() string {
	return n.InstallationLocation().Version(n.logger)
}

func (Node) Name() string {
	return "nodejs"
}

func (n Node) Match(_ string) bool {
	// match done in C
	return true
}

func (n Node) Ignore(args []string, envs []string) IgnoreType {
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
const nodeInitializeMJS = "/node_modules/dd-trace/initialize.mjs"

// InstallationLocation returns the location where the tracer library
// is installed on the host file system
func (n *Node) InstallationLocation() *InstallationLocation {
	if n.location == nil {
		n.location = n.ic.findInstallationLocation(
			n.logger,
			"datadog-apm-library-js", nodeInitJS,
			"nodejs", "js",
		)
	}

	return n.location
}

func (n Node) LanguageSupport(pi ProcessInfo) ([]EnvVar, error) {

	location := n.InstallationLocation().Get()

	// according to INPLAT-136
	if pi.CmdlineLanguage.Version != nil {

		// v >= 20.6.0
		if pi.CmdlineLanguage.Version.GreaterThanOrEqual(version.Must(version.NewVersion("20.6.0"))) {
			return mergedEnvVars(pi.Envs, []envValMerge{
				{
					Name: "NODE_OPTIONS",
					Val:  fmt.Sprintf("--import %s", filepath.Join(location, nodeInitializeMJS)),
					Sep:  " ",
				},
			})
		}

		// 20.6.0 > v >= 16.0.0
		if pi.CmdlineLanguage.Version.LessThan(version.Must(version.NewVersion("20.6.0"))) && pi.CmdlineLanguage.Version.GreaterThanOrEqual(version.Must(version.NewVersion("16.0.0"))) {
			return mergedEnvVars(pi.Envs, []envValMerge{
				{
					Name: "NODE_OPTIONS",
					Val:  fmt.Sprintf("--loader %s", filepath.Join(location, nodeInitializeMJS)),
					Sep:  " ",
				},
			})
		}
	}

	// v < 16.0.0 or no language cmdline args
	return mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name: "NODE_OPTIONS",
			Val:  fmt.Sprintf("--require %s", filepath.Join(location, nodeInitJS)),
			Sep:  " ",
		},
	})

}

type Java struct {
	logger *zap.Logger
	ic     InjectConfig

	location *InstallationLocation
}

func (j *Java) Version() string {
	return j.InstallationLocation().Version(j.logger)
}

func (Java) Name() string {
	return "jvm"
}

func (j Java) Match(exeFile string) bool {
	return true
}

func (Java) Ignore(args []string, envs []string) IgnoreType {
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

	return IgnoreTypeNone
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
func (j *Java) InstallationLocation() *InstallationLocation {
	if j.location == nil {
		j.location = j.ic.findInstallationLocation(
			j.logger,
			"datadog-apm-library-java", datadogJavaAgent,
			"java",
		)
	}

	return j.location
}

func (j *Java) LanguageSupport(pi ProcessInfo) ([]EnvVar, error) {
	location := j.InstallationLocation().Get()
	envVars, err := mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name: "JAVA_TOOL_OPTIONS",
			// having dd_crash_uploader.sh in path argument of -XX:OnError will trigger the automatic generation of the crash upload script
			// having dd_ome_notifier.sh in path argument of -XX:OnOutOfMemory error will trigger generation of OOME notifier script
			Val:    fmt.Sprintf("-javaagent:%s -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %%p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %%p\"", filepath.Join(location, datadogJavaAgent)),
			Sep:    " ",
			MaxLen: 1024,
		},
	})
	if err != nil {
		return nil, SkipLanguageSupportError{ReasonTag: "env_var_too_long", Reason: err.Error()}
	}

	return envVars, nil
}

type Ruby struct {
	logger *zap.Logger
	ic     InjectConfig

	location *InstallationLocation
}

func (r *Ruby) Version() string {
	return r.InstallationLocation().Version(r.logger)
}

func (Ruby) Name() string {
	return "ruby"
}

func (r Ruby) Match(exeFile string) bool {
	baseName := filepath.Base(exeFile)
	if strings.HasPrefix(baseName, "ruby") {
		suffix := baseName[4:]
		return validVersion(suffix)
	}
	return false
}

func (Ruby) Ignore(args []string, envs []string) IgnoreType {
	return IgnoreTypeNone
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (r *Ruby) InstallationLocation() *InstallationLocation {
	if r.location == nil {
		r.location = r.ic.findInstallationLocation(
			r.logger,
			"datadog-apm-library-ruby", "host_inject.rb",
			"ruby",
		)
	}

	return r.location
}

// LanguageSupport sets up the environment to make the datadog ruby library available
func (r Ruby) LanguageSupport(pi ProcessInfo) ([]EnvVar, error) {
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

	rootDir := r.InstallationLocation().Get()
	for _, fileName := range possibleLocations {
		path = filepath.Join(rootDir, fileName)
		if _, err := os.Stat(path + ".rb"); err == nil {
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

type DotNetBinary struct {
	*DotNet
}

func (DotNetBinary) Match(exeFile string) bool {
	f, err := os.Open(exeFile)
	if err != nil {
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

	location *InstallationLocation
}

func (PHP) Name() string {
	return "php"
}

func (p *PHP) Version() string {
	return p.InstallationLocation().Version(p.logger)
}

func (p PHP) Match(exeFile string) bool {
	baseName := filepath.Base(exeFile)
	for _, s := range []string{"apache", "apache2", "httpd", "frankenphp"} {
		if s == baseName {
			return true
		}
	}
	return strings.HasPrefix(baseName, "php")
}

func (*PHP) Ignore(args []string, envs []string) IgnoreType {
	return IgnoreTypeNone
}

// InstallationLocation returns the location where the tracer library is installed on the host file system
func (p *PHP) InstallationLocation() *InstallationLocation {
	if p.location == nil {
		p.location = p.ic.findInstallationLocation(
			p.logger,
			"datadog-apm-library-php", "version",
			"php",
		)
	}

	return p.location
}

func (p PHP) LanguageSupport(pi ProcessInfo) ([]EnvVar, error) {
	if pi.CmdlineLanguage.Version != nil {
		if pi.CmdlineLanguage.Version.LessThan(version.Must(version.NewVersion("7.0.0"))) {
			return nil, SkipLanguageSupportError{ReasonTag: "php5", Reason: "PHP 5 is not supported"}
		}
	}

	pkgRoot := p.InstallationLocation().Get()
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

	mergedVars, err := mergedEnvVars(pi.Envs, []envValMerge{
		{
			Name: "PHP_INI_SCAN_DIR",
			Val:  iniScanDirSeparator + iniScanDirPath,
		},
	})
	if err != nil {
		return nil, err
	}

	return append(mergedVars, EnvVar{Key: "DD_LOADER_PACKAGE_PATH", Value: pkgRoot}), nil
}

type InstallationLocation struct {
	get       func() string
	evaluated *string
}

func (i *InstallationLocation) Get() string {
	if i.evaluated != nil {
		return *i.evaluated
	}

	val := i.get()
	i.evaluated = &val
	return val
}

func (i *InstallationLocation) Version(logger *zap.Logger) string {
	fileName := filepath.Join(i.Get(), "version")
	data, err := os.ReadFile(fileName)
	if err != nil {
		logger.Debug("error reading version file", zap.String("file", fileName), zap.Error(err))
		return ""
	}

	return string(data)

}
