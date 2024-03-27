package usm

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"

	nodejsparser "github.com/datadog/preload_go/usm/nodejs"
)

type serviceExtractorFn func(pi ProcessInfo, args []string) string

const (
	javaJarFlag      = "-jar"
	javaJarExtension = ".jar"
	javaApachePrefix = "org.apache."
)

type ServiceMetadata struct {
	Cmdline        []string
	ServiceContext string
}

// ProcessInfo holds minimal information about the process (cannot use the other type because of circular imports)
type ProcessInfo struct {
	Args []string
	Envs []string
	Cwd  string
}

// List of binaries that usually have additional process context of what's running
var binsWithContext = map[string]serviceExtractorFn{
	"python":    parseCommandContextPython,
	"python2.7": parseCommandContextPython,
	"python3":   parseCommandContextPython,
	"python3.7": parseCommandContextPython,
	"ruby2.3":   parseCommandContext,
	"ruby":      parseCommandContext,
	"java":      parseCommandContextJava,
	"sudo":      parseCommandContext,
	"node":      parseCommandContextNodeJs,
}

func ExtractServiceMetadata(pi ProcessInfo) *ServiceMetadata {
	cmd := pi.Args
	if len(cmd) == 0 || len(cmd[0]) == 0 {
		return &ServiceMetadata{
			Cmdline: cmd,
		}
	}

	exe := cmd[0]
	// check if all args are packed into the first argument
	if len(cmd) == 1 {
		if idx := strings.IndexRune(exe, ' '); idx != -1 {
			exe = exe[0:idx]
			cmd = strings.Split(cmd[0], " ")
		}
	}

	// trim any quotes from the executable
	exe = strings.Trim(exe, "\"")

	// Extract executable from commandline args
	exe = trimColonRight(removeFilePath(exe))
	if !isRuneLetterAt(exe, 0) {
		exe = parseExeStartWithSymbol(exe)
	}

	if contextFn, ok := binsWithContext[exe]; ok {
		tag := contextFn(pi, cmd[1:])
		return &ServiceMetadata{
			Cmdline:        cmd,
			ServiceContext: tag,
		}
	}

	// trim trailing file extensions
	if i := strings.LastIndex(exe, "."); i > 0 {
		exe = exe[:i]
	}

	return &ServiceMetadata{
		Cmdline:        cmd,
		ServiceContext: exe,
	}
}

func removeFilePath(s string) string {
	if s != "" {
		return filepath.Base(s)
	}
	return s
}

// trimColonRight will remove any colon and its associated value right of the string
func trimColonRight(s string) string {
	if i := strings.Index(s, ":"); i > 0 {
		return s[:i]
	}

	return s
}

func isRuneLetterAt(s string, position int) bool {
	return len(s) > position && unicode.IsLetter(rune(s[position]))
}

// parseExeStartWithSymbol deals with exe that starts with special chars like "(", "-" or "["
func parseExeStartWithSymbol(exe string) string {
	if exe == "" {
		return exe
	}
	// drop the first character
	result := exe[1:]
	// if last character is also special character, also drop it
	if result != "" && !isRuneLetterAt(result, len(result)-1) {
		result = result[:len(result)-1]
	}
	return result
}

// In most cases, the best context is the first non-argument / environment variable, if it exists
func parseCommandContext(_ ProcessInfo, args []string) string {
	var prevArgIsFlag bool

	for _, a := range args {
		hasFlagPrefix, isEnvVariable := strings.HasPrefix(a, "-"), strings.ContainsRune(a, '=')
		shouldSkipArg := prevArgIsFlag || hasFlagPrefix || isEnvVariable

		if !shouldSkipArg {
			if c := trimColonRight(removeFilePath(a)); isRuneLetterAt(c, 0) {
				return c
			}
		}

		prevArgIsFlag = hasFlagPrefix
	}

	return ""
}

func parseCommandContextPython(_ ProcessInfo, args []string) string {
	var (
		prevArgIsFlag bool
		moduleFlag    bool
	)

	for _, a := range args {
		hasFlagPrefix, isEnvVariable := strings.HasPrefix(a, "-"), strings.ContainsRune(a, '=')

		shouldSkipArg := prevArgIsFlag || hasFlagPrefix || isEnvVariable

		if !shouldSkipArg || moduleFlag {
			if c := trimColonRight(removeFilePath(a)); isRuneLetterAt(c, 0) {
				return c
			}
		}

		if hasFlagPrefix && a == "-m" {
			moduleFlag = true
		}

		prevArgIsFlag = hasFlagPrefix
	}

	return ""
}

func parseCommandContextJava(_ ProcessInfo, args []string) string {
	prevArgIsFlag := false

	for _, a := range args {
		hasFlagPrefix := strings.HasPrefix(a, "-")
		includesAssignment := strings.ContainsRune(a, '=') ||
			strings.HasPrefix(a, "-X") ||
			strings.HasPrefix(a, "-javaagent:") ||
			strings.HasPrefix(a, "-verbose:")
		shouldSkipArg := prevArgIsFlag || hasFlagPrefix || includesAssignment
		if !shouldSkipArg {
			arg := removeFilePath(a)

			if arg = trimColonRight(arg); isRuneLetterAt(arg, 0) {
				if strings.HasSuffix(arg, javaJarExtension) {
					return arg[:len(arg)-len(javaJarExtension)]
				}

				if strings.HasPrefix(arg, javaApachePrefix) {
					// take the project name after the package 'org.apache.' while stripping off the remaining package
					// and class name
					arg = arg[len(javaApachePrefix):]
					if idx := strings.Index(arg, "."); idx != -1 {
						return arg[:idx]
					}
				}
				if idx := strings.LastIndex(arg, "."); idx != -1 && idx+1 < len(arg) {
					// take just the class name without the package
					return arg[idx+1:]
				}

				return arg
			}
		}

		prevArgIsFlag = hasFlagPrefix && !includesAssignment && a != javaJarFlag
	}

	return ""
}
func parseCommandContextNodeJs(pi ProcessInfo, args []string) string {
	skipNext := false
	for _, a := range args {
		if skipNext {
			skipNext = false
			continue
		}
		if strings.HasPrefix(a, "-") {
			if a == "-r" || a == "--require" {
				// next arg can be a js file but not the entry point. skip it
				skipNext = !strings.ContainsRune(a, '=') // in this case the value is already in this arg
				continue
			}
		} else if strings.HasSuffix(strings.ToLower(a), ".js") {
			absFile := abs(filepath.Clean(a), pi.Cwd)
			if _, err := os.Stat(absFile); err == nil {
				value, ok := nodejsparser.FindNameFromNearestPackageJSON(absFile)
				if ok {
					return value
				}
				break
			}
		}
	}
	return ""
}

// abs returns the path itself if already absolute or the absolute path by joining cwd with path
func abs(path string, cwd string) string {
	if filepath.IsAbs(path) || len(cwd) == 0 {
		return path
	}
	return filepath.Join(cwd, path)
}
