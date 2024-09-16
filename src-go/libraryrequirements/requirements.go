package libraryrequirements

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/hashicorp/go-version"
	"go.uber.org/zap"
)

type OsInfo struct {
	OS   string
	Arch string
	Libc LibC
}

type RequirementArgs struct {
	FileName string
	Args     []string
	Envs     []string
	Os       OsInfo
}

type Requirements struct {
	SchemaVersion int        `json:"version"`
	DenyList      []DenyList `json:"deny"`
	Host          Host       `json:"host"`
}

type DenyList struct {
	Id            string            `json:"id"`
	OS            *string           `json:"os"`
	Commands      []string          `json:"cmds"`
	ArgumentLists []ArgumentList    `json:"args"`
	EnvVars       map[string]string `json:"envars"`
}

type ArgumentList struct {
	Arguments []string `json:"args"`
	Position  *int     `json:"position"`
}

type Host struct {
	Windows WindowsHost `json:"windows"`
	Linux   LinuxHost   `json:"linux"`
	MacOs   MacOsHost   `json:"macos"`
}

type WindowsHost struct {
	X64   ArchSupport `json:"x64"`
	X86   ArchSupport `json:"x86"`
	Arm64 ArchSupport `json:"arm64"`
}

type MacOsHost struct {
	X64   ArchSupport `json:"x64"`
	Arm64 ArchSupport `json:"arm64"`
}

type LinuxHost struct {
	X64   LinuxArchSupport `json:"x64"`
	X86   LinuxArchSupport `json:"x86"`
	Arm64 LinuxArchSupport `json:"arm64"`
}

type ArchSupport struct {
	IsSupported bool `json:"supported"`
}

type LinuxArchSupport struct {
	IsSupported bool             `json:"supported"`
	Glibc       NativeDependency `json:"glibc"`
	Musl        NativeDependency `json:"musl"`
}

type NativeDependency struct {
	IsSupported            bool             `json:"supported"`
	RequiredMinimumVersion *RequiredVersion `json:"min"`
}

type RequiredVersion struct {
	version.Version
}

// UnmarshalJSON Implement UnmarshalJSON to enforce allowed values
func (rv *RequiredVersion) UnmarshalJSON(data []byte) error {
	var versionStr string
	if err := json.Unmarshal(data, &versionStr); err != nil {
		return err
	}

	if versionStr == "" {
		return nil
	}

	v, err := version.NewVersion(versionStr)
	if err != nil {
		return err
	}

	*rv = RequiredVersion{Version: *v}
	return nil
}

// ParseRequirements parses the provided JSON file into a Requirements struct
func ParseRequirements(data []byte) (*Requirements, error) {
	ld := &Requirements{}
	err := json.Unmarshal(data, ld)
	if err != nil {
		return nil, err
	}

	// validate expected values
	if ld.SchemaVersion != 1 {
		return nil, fmt.Errorf("parsed library deny list expected version 1 but had version %d", ld.SchemaVersion)
	}

	return ld, nil
}

func ParseRequirementsForInstallationLocation(installationLocation string, logger *zap.Logger) *Requirements {
	fileName := filepath.Join(installationLocation, "requirements.json")
	data, err := os.ReadFile(fileName)
	if err != nil {
		logger.Debug("error reading requirements.json file", zap.String("file", fileName), zap.Error(err))
		return nil
	}

	deny, err := ParseRequirements(data)
	if err != nil {
		logger.Debug("error parsing requirements.json file", zap.String("file", fileName), zap.Error(err))
		return nil
	}

	return deny
}

func (d NativeDependency) Supports(libc LibC) bool {
	if !d.IsSupported {
		return false
	}

	if d.RequiredMinimumVersion == nil {
		return true
	}

	return libc.AtLeastVersionByVersion(&d.RequiredMinimumVersion.Version)
}

func (d LinuxArchSupport) isSupported(libc LibC) bool {
	if !d.IsSupported {
		return false
	}

	if libc.IsGlibc() {
		return d.Glibc.Supports(libc)
	}

	if libc.IsMusl() {
		return d.Musl.Supports(libc)
	}

	return false
}

func wildcardMatch(pattern string, str string, caseSensitive bool) bool {
	// Handle the simple case
	if !strings.ContainsAny(pattern, `*?\`) {
		if caseSensitive {
			return pattern == str
		}

		return strings.EqualFold(pattern, str)
	}

	var compareRune func(p rune, s rune) bool
	if caseSensitive {
		compareRune = func(p rune, s rune) bool {
			return p == s
		}
	} else {
		compareRune = func(p rune, s rune) bool {
			// The following is based on the string.EqualFold implementation
			// https://cs.opensource.google/go/go/+/master:src/strings/strings.go;l=1240?q=EqualFold&ss=go%2Fgo

			// Easy case.
			if p == s {
				return true
			}

			// Make p < s to simplify what follows.
			if p < s {
				p, s = s, p
			}
			// Fast check for ASCII.
			if p < utf8.RuneSelf {
				// ASCII only, s/p must be upper/lower case
				return 'A' <= s && s <= 'Z' && p == s+'a'-'A'
			}

			// General case. SimpleFold(x) returns the next equivalent rune > x
			// or wraps around to smaller values.
			r := unicode.SimpleFold(s)
			for r != s && r < p {
				r = unicode.SimpleFold(r)
			}

			return r == p
		}
	}

	patternRunes := []rune(pattern)
	strRunes := []rune(str)

	// Helper function for recursion
	var match func(patternIndex int, stringIndex int, allowWildcards bool) bool

	match = func(patternIndex int, stringIndex int, allowWildcards bool) bool {
		// If we reach the end of both the pattern and the string, we have a match
		if patternIndex == len(patternRunes) && stringIndex == len(strRunes) {
			return true
		}

		// If the pattern is finished but the string is not, no match
		if patternIndex == len(patternRunes) {
			return false
		}

		if allowWildcards {
			if patternRunes[patternIndex] == '\\' {
				// If we are at the end of the pattern, no match
				if patternIndex+1 == len(patternRunes) {
					return false
				}

				// If the next character is a wildcard, we need to match it exactly
				if patternRunes[patternIndex+1] == '*' ||
					patternRunes[patternIndex+1] == '?' ||
					patternRunes[patternIndex+1] == '\\' {
					return match(patternIndex+1, stringIndex, false)
				}

				// If the next character is not a wildcard, this is an invalid pattern.
				// These should be caught by the schema tester, so we can just abandon here.
				return false
			}

			// Handle '*' wildcard
			if patternRunes[patternIndex] == '*' {
				// '*' can match zero or more characters:
				// 1. Match zero characters: move to the next pattern character (patternIndex+1)
				// 2. Match one or more characters: move to the next  character (stringIndex+1)
				return match(patternIndex+1, stringIndex, true) ||
					(stringIndex < len(strRunes) && match(patternIndex, stringIndex+1, true))
			}

			// Handle '?' wildcard
			if patternRunes[patternIndex] == '?' && stringIndex < len(strRunes) {
				return match(patternIndex+1, stringIndex+1, true)
			}
		}

		// Handle exact match
		if stringIndex < len(strRunes) && compareRune(patternRunes[patternIndex], strRunes[stringIndex]) {
			return match(patternIndex+1, stringIndex+1, true)
		}

		// If no conditions are met, no match
		return false
	}

	// Start the recursion
	return match(0, 0, true)
}

func isCommandMatch(fileName string, oneOfCommands []string) bool {
	if len(oneOfCommands) == 0 {
		// No requirements is always considered a match
		return true
	}
	// is the filename included in this deny list?
	for _, pattern := range oneOfCommands {
		// TODO: this doesn't support Windows-style path separators currently,
		// but nor does a lot of places currently
		if match, _ := doublestar.Match(pattern, fileName); match {
			return true
		}
	}

	return false
}

func isEnvMatch(actualEnv []string, requiredEnvVars map[string]string, caseSensitiveComparison bool) bool {
	if len(requiredEnvVars) == 0 {
		// No requirements is always considered a match
		return true
	}

	if len(actualEnv) == 0 {
		// can't be a match
		return false
	}

	for key, value := range requiredEnvVars {
		envMatch := false

		for _, envar := range actualEnv {
			separatorIndex := strings.Index(envar, "=")
			beforeEqual := ""
			if separatorIndex != -1 {
				beforeEqual = envar[:separatorIndex]
			} else {
				// No '=' in the env var string, strange...
				continue
			}

			if !wildcardMatch(key, beforeEqual, caseSensitiveComparison) {
				// Not a match for this key
				continue
			}

			if value == "" {
				envMatch = true
				break
			}

			if separatorIndex+1 >= len(envar) {
				// No value after the '=', not a match
				continue
			}

			afterEqual := envar[separatorIndex+1:]
			if afterEqual == value {
				envMatch = true
				break
			}
		}

		if !envMatch {
			return false
		}
	}

	// We matched each of the required environment variables
	return true
}

func isArgsMatch(args []string, requiredArgs []ArgumentList) bool {
	if len(requiredArgs) == 0 {
		// No requirements is always considered a match
		return true
	}

	matchesAtPosition := func(startPosition int, args []string, requiredArgs []string) bool {
		if startPosition < 0 || startPosition+len(requiredArgs) > len(args) {
			return false
		}

		for i, pattern := range requiredArgs {
			if !wildcardMatch(pattern, args[startPosition+i], true) {
				return false
			}
		}

		// They all matched
		return true
	}

	for _, requiredArg := range requiredArgs {
		isArgMatch := false

		// if we have a position, check that specific location only, otherwise check all positions
		if requiredArg.Arguments == nil {
			// not a valid configuration, skip
		} else if requiredArg.Position != nil {
			startPosition := *requiredArg.Position
			if startPosition < 0 {
				startPosition = len(args) + startPosition
			}

			isArgMatch = matchesAtPosition(startPosition, args, requiredArg.Arguments)
		} else {
			lastPosition := len(args) - len(requiredArg.Arguments)
			for i := 0; i <= lastPosition; i++ {
				if matchesAtPosition(i, args, requiredArg.Arguments) {
					isArgMatch = true
					break
				}
			}
		}

		if !isArgMatch {
			return false
		}
	}

	// We matched each of the required environment variables
	return true
}

func (d Requirements) SupportedHost(info OsInfo) bool {
	switch info.OS {
	case "windows":
		switch info.Arch {
		case "386":
			return d.Host.Windows.X86.IsSupported
		case "amd64":
			return d.Host.Windows.X64.IsSupported
		case "arm64":
			return d.Host.Windows.Arm64.IsSupported
		default:
			return false
		}
	case "darwin":
		switch info.Arch {
		case "amd64":
			return d.Host.MacOs.X64.IsSupported
		case "arm64":
			return d.Host.MacOs.Arm64.IsSupported
		default:
			return false
		}
	case "linux":
		switch info.Arch {
		case "386":
			return d.Host.Linux.X86.isSupported(info.Libc)
		case "amd64":
			return d.Host.Linux.X64.isSupported(info.Libc)
		case "arm64":
			return d.Host.Linux.Arm64.isSupported(info.Libc)
		default:
			return false
		}
	default:
		return false
	}
}

func (d Requirements) IgnoreCommand(info RequirementArgs) (bool, string) {

	caseSensitiveComparison := info.Os.OS != "windows"

	// check deny list
	for _, deny := range d.DenyList {
		if deny.OS != nil && *deny.OS != info.Os.OS {
			// OS-specific rule for other OS, so skip
			continue
		}

		if !isCommandMatch(info.FileName, deny.Commands) {
			continue
		}

		if !isEnvMatch(info.Envs, deny.EnvVars, caseSensitiveComparison) {
			continue
		}

		if !isArgsMatch(info.Args, deny.ArgumentLists) {
			continue
		}

		// We matched everything, so ignore
		return true, deny.Id
	}

	// Didn't find anything to ignore
	return false, ""
}
