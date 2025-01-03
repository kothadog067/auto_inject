package langprocessor

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/hashicorp/go-version"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/ignoretype"
	"github.com/datadog/preload_go/reader"
)

type DotNet struct {
	logger *zap.Logger
	ic     InjectConfig

	location *string
}

func NewDotNetProcessor(logger *zap.Logger, ic InjectConfig, location *string) *DotNet {
	return &DotNet{
		logger:   logger,
		ic:       ic,
		location: location,
	}
}

func (d *DotNet) Version() string {
	return versionForLocation(d.InstallationLocation(), d.logger)
}

func (DotNet) Name() string {
	return "dotnet"
}

func (d DotNet) Match(exeFile string) bool {
	return filepath.Base(exeFile) == "dotnet"
}

const datadogDotNetInstrumented = "Datadog.Trace.ClrProfiler.Native"

func (d DotNet) Ignore(args []string, envs []string) ignoretype.IgnoreType {
	// if it's just the word `dotnet` by itself, don't instrument
	if len(args) == 1 && args[0] == "dotnet" {
		return ignoretype.IgnoreTypeNotService
	}

	// Don't instrument if the tracer is already installed...
	//
	// From Kevin Gosse:
	//    - CORECLR_ENABLE_PROFILING=1
	//    - CORECLR_PROFILER_PATH environment variables set
	//
	// it means that a profiler is attached, it doesn't really matter
	// if it's ours or another vendor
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
		return ignoretype.IgnoreTypeAlreadyInstrumented
	}

	ignoreArgs := map[string]bool{
		"build":   true,
		"clean":   true,
		"restore": true,
		"publish": true,
	}

	if len(args) > 1 {
		// Ignore only if the first arg match with the ignore list
		if ignoreArgs[args[1]] {
			return ignoretype.IgnoreTypeNotService
		}
		// Check to see if there's a DLL on the command line that
		// contains the string Datadog.Trace.ClrProfiler.Native
		// If so, it's already instrumented with Datadog,
		// ignore the process
		for _, v := range args[1:] {
			if strings.HasSuffix(v, ".dll") {
				if f, err := os.Open(v); err == nil {
					defer f.Close()
					offset, err := reader.Index(f, datadogDotNetInstrumented)
					if offset != -1 && err == nil {
						return ignoretype.IgnoreTypeAlreadyInstrumented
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
			return ignoretype.IgnoreTypeAlreadyInstrumented
		}

		// does the binary contain the string Datadog.Trace.ClrProfiler.Native (this should cover all single-file deployments)
		// if so, it's already instrumented with Datadog, ignore the process
		if f, err := os.Open(args[0]); err == nil {
			defer f.Close()
			offset, err := reader.Index(f, datadogDotNetInstrumented)
			if offset != -1 && err == nil {
				return ignoretype.IgnoreTypeAlreadyInstrumented
			}
		}

		// check if there's a .dll in the directory with the same name as the binary used to launch it
		// if so, check if it has the Datadog.Trace.ClrProfiler.Native string
		// if so, it's already instrumented with Datadog, ignore the process
		if f, err := os.Open(args[0] + ".dll"); err == nil {
			defer f.Close()
			offset, err := reader.Index(f, datadogDotNetInstrumented)
			if offset != -1 && err == nil {
				return ignoretype.IgnoreTypeAlreadyInstrumented
			}
		}

	}

	return ignoretype.IgnoreTypeNone
}

const dotnetSO = "Datadog.Trace.ClrProfiler.Native.so"

// InstallationLocation returns the location where the tracer
// library is installed on the host file system.
func (d *DotNet) InstallationLocation() string {
	if d.location == nil {
		d.location = ptr(d.ic.findInstallationLocation(
			d.logger,
			"datadog-apm-library-dotnet", dotnetSO,
			"dotnet",
		))
	}

	return *d.location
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

	location := d.InstallationLocation()

	envInfo := DotNetCoreEnvironmentInfo{
		LibVersion:           d.Version(),
		InstallationLocation: location,
		OS:                   runtime.GOOS,
		Libc:                 libc,
		Arch:                 arch,
	}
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
