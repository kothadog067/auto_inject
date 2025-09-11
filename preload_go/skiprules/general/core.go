//go:build linux

package general

import (
	"os"
	"path/filepath"
	"strings"
	
	"github.com/bmatcuk/doublestar/v4"
)

// Environment variable constants for overrides
const (
	overrideForceInjectionEnv   = "DD_APM_INSTRUMENTATION_DEBUG_FORCE"
	overrideForceInjectionValue = "true"
	overrideSkipInjectionEnv    = "DD_APM_INSTRUMENTATION_DEBUG_DENY"
	overrideSkipInjectionValue  = "true"
)

// CheckOverrideForceInjection checks if force injection is enabled via environment
func CheckOverrideForceInjection(envs []string) bool {
	expectedVar := overrideForceInjectionEnv + "=" + overrideForceInjectionValue
	for _, env := range envs {
		if env == expectedVar {
			return true
		}
	}
	return false
}

// CheckOverrideSkipInjection checks if skip injection is enabled via environment
func CheckOverrideSkipInjection(envs []string) bool {
	expectedVar := overrideSkipInjectionEnv + "=" + overrideSkipInjectionValue
	for _, env := range envs {
		if env == expectedVar {
			return true
		}
	}
	return false
}

// DenyCentralized uses centralized configuration to determine if a process should be denied
func DenyCentralized(langMatched bool, executablePath string, args []string) DenyInfo {
	executableName := filepath.Base(executablePath)
	
	// Check global deny commands
	if CheckGlobalDenyCommand(executableName) {
		return DenyInfo{
			Deny:          true,
			BlockChildren: false,
			Reason:        FilenameMatch,
			Match:         executableName,
		}
	}
	
	// Check forbidden directories
	if denied, match := CheckForbiddenDirectory(executablePath); denied {
		return DenyInfo{
			Deny:          true,
			BlockChildren: true,
			Reason:        DeniedDirMatch,
			Match:         match,
		}
	}
	
	// Check wildcard patterns
	denyPatterns := GetDenyPatterns()
	for _, pattern := range denyPatterns {
		if matched, _ := doublestar.Match(pattern, executablePath); matched {
			return DenyInfo{
				Deny:          true,
				BlockChildren: false,
				Reason:        WildcardMatch,
				Match:         pattern,
			}
		}
	}
	
	// Check Spark launcher
	if denied, match := CheckSparkLauncher(args); denied {
		return DenyInfo{
			Deny:          true,
			BlockChildren: false,
			Reason:        SparkLauncherMatch,
			Match:         match,
		}
	}
	
	// Check shell scripts
	if result := checkShellScripts(args); result.Deny {
		return result
	}
	
	// Check shebang scripts in system directories
	if result := checkShebang(args); result.Deny {
		return result
	}
	
	return DenyInfo{Deny: false}
}

// checkShellScripts checks if any arguments are shell scripts that should be denied
func checkShellScripts(args []string) DenyInfo {
	for _, arg := range args {
		arg = strings.Trim(arg, " ")
		if arg == "" {
			continue
		}
		
		base := filepath.Base(arg)
		if CheckShellScriptDeny(base) {
			return DenyInfo{
				Deny:          true,
				BlockChildren: true,
				Reason:        ShellScriptMatch,
				Match:         base,
			}
		}
	}
	return DenyInfo{Deny: false}
}

// checkShebang checks for shebang scripts in system directories
func checkShebang(argsList []string) DenyInfo {
	if len(argsList) < 2 {
		return DenyInfo{Deny: false}
	}

	lastArg := argsList[len(argsList)-1]
	if !strings.HasPrefix(lastArg, "/") {
		return DenyInfo{Deny: false}
	}

	if !IsSystemDirectory(lastArg) {
		return DenyInfo{Deny: false}
	}

	if IsAllowedSystemShebang(lastArg) {
		return DenyInfo{Deny: false}
	}

	file, err := os.Open(lastArg)
	if err != nil {
		return DenyInfo{Deny: false}
	}
	defer file.Close()

	// Read first few bytes to check for shebang
	buffer := make([]byte, 32)
	n, err := file.Read(buffer)
	if err != nil || n < 2 {
		return DenyInfo{Deny: false}
	}

	content := string(buffer[:n])
	if strings.HasPrefix(content, "#!") {
		return DenyInfo{
			Deny:          true,
			BlockChildren: false,
			Reason:        SheBangSystemDirMatch,
			Match:         lastArg,
		}
	}

	return DenyInfo{Deny: false}
}