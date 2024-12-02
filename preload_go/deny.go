package preload_go

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

type DenyReason string

const (
	FullPathmatch         DenyReason = "executable full path match"
	FilenameMatch         DenyReason = "executable filename match"
	WildcardMatch         DenyReason = "executable wilcard match"
	ShellScriptMatch      DenyReason = "shell script argument filename match"
	SystemDirMatch        DenyReason = "executable in system dir"
	SheBangSystemDirMatch DenyReason = "shebang in system dir"
	DeniedDirMatch        DenyReason = "executable in denied dir"
)

type DenyInfo struct {
	Deny          bool
	BlockChildren bool
	Reason        DenyReason
	Match         string
}

func Deny(cle CommandLineEvaluator, executablePath string, args []string) DenyInfo {
	executableName := filepath.Base(executablePath)

	// This needs to be run first, because shell scripts will be denied latter
	switch executableName {
	case "sh", "bash", "ash", "zsh", "ksh", "fish":
		for _, arg := range args {
			arg = strings.Trim(arg, " ")
			// check option
			if len(arg) == 0 || arg[0] == '-' {
				continue
			}
			argName := filepath.Base(arg)
			if shellDenyScripts[argName] {
				return DenyInfo{
					Deny:          true,
					BlockChildren: true,
					Reason:        ShellScriptMatch,
					Match:         argName,
				}
			}
		}
	}

	if denyInfo, ok := denySystemDir(cle, executablePath, args); ok {
		return denyInfo
	}

	if denyInfo, ok := denyParentDir(cle, executablePath); ok {
		return denyInfo
	}

	if denyFullPath[executablePath] {
		return DenyInfo{
			Deny:          true,
			BlockChildren: false,
			Reason:        FullPathmatch,
			Match:         executablePath,
		}
	}

	if denyCmds[executableName] {
		return DenyInfo{
			Deny:          true,
			BlockChildren: false,
			Reason:        FilenameMatch,
			Match:         executableName,
		}
	}

	for _, v := range denyPatterns {
		if match, _ := doublestar.Match(v, executablePath); match {
			return DenyInfo{
				Deny:          true,
				BlockChildren: false,
				Reason:        WildcardMatch,
				Match:         v,
			}
		}
	}

	return DenyInfo{
		Deny: false,
	}
}

func denySystemDir(cle CommandLineEvaluator, executablePath string, args []string) (DenyInfo, bool) {
	if _, ok := cle.matchInterpretor(executablePath); ok {
		return denyShebang(args)
	}
	// executablePath is already resolved
	if !fileInSystemDir(executablePath) {
		return DenyInfo{}, false
	}
	return DenyInfo{
		Deny:          true,
		BlockChildren: false,
		Reason:        SystemDirMatch,
		Match:         executablePath,
	}, true
}

func denyShebang(argsList []string) (DenyInfo, bool) {
	if len(argsList) < 2 {
		return DenyInfo{}, false
	}
	var arg string
	execArgs := argsList[1:]
L:
	for _, arg = range execArgs {
		if len(arg) == 0 {
			return DenyInfo{}, false
		}
		switch arg[0] {
		case '-':
			continue
		case '/':
			break L
		default:
			return DenyInfo{}, false
		}
	}
	if _, ok := sheBangAllowed[arg]; ok {
		return DenyInfo{}, false
	}
	absPath, err := resolveAbsPath(arg)
	if err != nil {
		return DenyInfo{}, false
	}
	if !fileInSystemDir(absPath) {
		return DenyInfo{}, false
	}
	if !hasShebangHeader(absPath) {
		return DenyInfo{}, false
	}

	return DenyInfo{
		Deny:          true,
		BlockChildren: false,
		Reason:        SheBangSystemDirMatch,
		Match:         absPath,
	}, true
}

func hasShebangHeader(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()

	buf := make([]byte, 2)
	_, err = file.Read(buf)
	if err != nil {
		return false
	}
	return buf[0] == '#' && buf[1] == '!'
}

func resolveAbsPath(path string) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(absPath)
}

var sheBangAllowed = map[string]struct{}{
	// some python packages can also be installed by apt/apk/yum/zypper
	// without passing by pip, they end up in /usr/bin
	"/usr/bin/gunicorn":     {},
	"/usr/bin/flask":        {},
	"/usr/bin/uvicorn":      {},
	"/usr/bin/django-admin": {},
	"/usr/bin/celery":       {},
	"/usr/bin/scrapy":       {},
	// some ruby packages can be installed by apt/apk/yum/zypper
	// without passing by gem, they end up in /usr/bin
	// allowing only the relevant ones
	"/usr/bin/bundle":        {},
	"/usr/bin/bundler":       {},
	"/usr/bin/puma":          {},
	"/usr/bin/unicorn":       {},
	"/usr/bin/unicorn_rails": {},
	"/usr/bin/rainbows":      {},
	"/usr/bin/thin":          {},
	"/usr/bin/sidekiq":       {},
	"/usr/bin/passenger":     {},
}

var systemDirectories = map[string]struct{}{
	"/bin":      {},
	"/sbin":     {},
	"/usr/bin":  {},
	"/usr/sbin": {},
}

func fileInSystemDir(path string) bool {
	dir := filepath.Dir(path)
	_, ok := systemDirectories[dir]
	return ok
}

var forbiddenDirs = []string{
	"/opt/datadog-agent",
	"/opt/datadog-packages",
	"/etc/datadog-agent",
}

func denyParentDir(cle CommandLineEvaluator, executablePath string) (DenyInfo, bool) {
	dir := filepath.Dir(executablePath)
	for _, forbiddenDir := range forbiddenDirs {
		if strings.HasPrefix(dir, forbiddenDir) {
			return DenyInfo{
				Deny:          true,
				BlockChildren: true,
				Reason:        DeniedDirMatch,
				Match:         forbiddenDir,
			}, true
		}
	}
	return DenyInfo{}, false
}
