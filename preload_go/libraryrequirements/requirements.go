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
	OS   string // the GOOS value
	Arch string // the GOARCH value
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
	NativeDeps    NativeDeps `json:"native_deps"`
}

type NativeDeps struct {
	GlibcSupport []GlibcSupport `json:"glibc"`
	MuslSupport  []MuslSupport  `json:"musl"`
}

type GlibcSupport struct {
	Arch                   string           `json:"arch"`
	IsSupported            bool             `json:"supported"`
	RequiredMinimumVersion *RequiredVersion `json:"min"`
}

type MuslSupport struct {
	Arch        string `json:"arch"`
	IsSupported bool   `json:"supported"`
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

func (g GlibcSupport) isSupported(libc LibC) bool {
	if !g.IsSupported || !libc.IsGlibc() {
		return false
	}

	if g.RequiredMinimumVersion == nil {
		return true
	}

	return libc.AtLeastVersionByVersion(&g.RequiredMinimumVersion.Version)
}

func (g MuslSupport) isSupported(libc LibC) bool {
	return g.IsSupported && libc.IsMusl()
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

func goArchToRequirementsArch(goarch string) string {
	switch goarch {
	case "amd64":
		return "x64"
	case "386":
		return "x86"
	default:
		return goarch
	}
}

func (d Requirements) SupportedHost(info OsInfo) (bool, string) {
	switch info.OS {
	case "linux":
		arch := goArchToRequirementsArch(info.Arch)
		if info.Libc.IsGlibc() {
			for _, glibc := range d.NativeDeps.GlibcSupport {
				if glibc.Arch == arch {
					if glibc.isSupported(info.Libc) {
						return true, ""
					}

					return false, "glibc_version_not_supported"
				}
			}

			// No explicit support, so assume not supported
			return false, "glibc_version_not_supported"
		} else if info.Libc.IsMusl() {
			for _, musl := range d.NativeDeps.MuslSupport {
				if musl.Arch == arch {
					if musl.isSupported(info.Libc) {
						return true, ""
					}

					return false, "musl_not_supported"
				}
			}

			// No explicit support, so assume not supported
			return false, "musl_not_supported"
		}

		// Unknown libc
		return false, "unknown_libc"
	default:
		// No additional requirement checks
		return true, ""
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

func (d Requirements) OverrideAndForceInjection(envars []string) bool {
	for _, envar := range envars {
		if envar == "DD_INJECT_FORCE=1" || envar == "DD_INJECT_FORCE=true" {
			return true
		}
	}
	return false
}
