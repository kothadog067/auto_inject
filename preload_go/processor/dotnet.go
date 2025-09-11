//go:build linux

package processor

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/hashicorp/go-version"

	"github.com/datadog/preload_go/env"
	"github.com/datadog/preload_go/inject"
	"github.com/datadog/preload_go/reader"
	"github.com/datadog/preload_go/skiprules/dotnet"
)

func NewDotNet(ic inject.Config) *DotNet {
	return &DotNet{Config: ic}
}

type DotNet struct {
	Config inject.Config

	location *string
}

func (d *DotNet) Version() string {
	return versionForLocation(d.InstallationLocation(), d.Config.Logger)
}

func (DotNet) Name() string {
	return "dotnet"
}

const datadogDotNetInstrumented = "Datadog.Trace.ClrProfiler.Native"

func (d DotNet) Ignore(args []string, envs []string) IgnoreType {
	// Check for bare dotnet command
	if dotnet.CheckBareCommand(args) {
		return IgnoreTypeNotService
	}
	
	// Check for existing profiler environment variables
	if dotnet.CheckProfilerEnvVars(envs) {
		return IgnoreTypeAlreadyInstrumented
	}
	
	// Check ignore subcommands
	if isIgnored, _ := dotnet.CheckIgnoreSubcommand(args); isIgnored {
		return IgnoreTypeNotService
	}
	
	// Check for existing instrumentation in DLLs
	marker := dotnet.GetInstrumentationMarker()
	if len(args) > 1 {
		for _, v := range args[1:] {
			if strings.HasSuffix(v, ".dll") {
				if f, err := os.Open(v); err == nil {
					defer f.Close()
					offset, err := reader.Index(f, marker)
					if offset != -1 && err == nil {
						return IgnoreTypeAlreadyInstrumented
					}
				}
			}
		}
	}

	if len(args) >= 1 {
		// Check binary for instrumentation marker
		if f, err := os.Open(args[0]); err == nil {
			defer f.Close()
			offset, err := reader.Index(f, marker)
			if offset != -1 && err == nil {
				return IgnoreTypeAlreadyInstrumented
			}
		}

		// Check .dll with same name as binary
		if f, err := os.Open(args[0] + ".dll"); err == nil {
			defer f.Close()
			offset, err := reader.Index(f, marker)
			if offset != -1 && err == nil {
				return IgnoreTypeAlreadyInstrumented
			}
		}
	}
	
	return IgnoreTypeNone
}

const dotnetSO = "Datadog.Trace.ClrProfiler.Native.so"

// InstallationLocation returns the location where the tracer
// library is installed on the host file system.
func (d *DotNet) InstallationLocation() string {
	if d.location == nil {
		d.location = ptr(d.Config.FindInstallationLocation(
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
		switch env.Arch {
		case "x64":
			// linux-musl-x64
			return true, nil
		case "arm64":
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

func (d *DotNet) LanguageSupport(pi inject.Process) ([]env.Var, error) {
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

	envVars := []env.Var{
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

	merged, err := env.Merged(pi.Envs, []env.ValMerge{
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
