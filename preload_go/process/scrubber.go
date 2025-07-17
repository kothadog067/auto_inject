package process

import (
	"bytes"
	"regexp"
	"strings"
)

var (
	defaultSensitiveWords = []string{
		"*password*", "*passwd*", "*mysql_pwd*",
		"*access_token*", "*auth_token*",
		"*api_key*", "*apikey*",
		"*secret*", "*credentials*", "stripetoken",
	}

	forbiddenSymbolsRegex = "[^a-zA-Z0-9_*]"
	patterns              []DataScrubberPattern
)

func init() {
	patterns = CompileStringsToRegex(defaultSensitiveWords)
}

// ScrubCommandLine scrubs sensitive information from the command line arguments. It's an adapted version of the
// DataScrubber from the Datadog Agent.
// https://github.com/DataDog/datadog-agent/blob/5ba5f1576b2619d695896e789194a9a7a82bd946/pkg/process/procutil/data_scrubber.go#L166
func ScrubCommandLine(cmdline string) string {
	newCmdline := cmdline
	rawCmdline := cmdline
	lowerCaseCmdline := strings.ToLower(rawCmdline)
	changed := false
	for _, pattern := range patterns {
		// fast check with direct pattern
		if !strings.Contains(lowerCaseCmdline, pattern.FastCheck) {
			continue
		}

		if pattern.Re.MatchString(rawCmdline) {
			changed = true
			rawCmdline = pattern.Re.ReplaceAllString(rawCmdline, "${key}${delimiter}********")
		}
	}

	if changed {
		newCmdline = rawCmdline
	}

	return newCmdline
}

type DataScrubberPattern struct {
	FastCheck string
	Re        *regexp.Regexp
}

// CompileStringsToRegex compile each word in the slice into a regex pattern to match
// against the cmdline arguments
// The word must contain only word characters ([a-zA-z0-9_]) or wildcards *
func CompileStringsToRegex(words []string) []DataScrubberPattern {
	compiledRegexps := make([]DataScrubberPattern, 0, len(words))

	// forbiddenSymbolsRegex defined in `data_scrubber_<platform>.go` because it's platform dependent
	forbiddenSymbols := regexp.MustCompile(forbiddenSymbolsRegex)

	for _, word := range words {
		if forbiddenSymbols.MatchString(word) {
			// log.Warnf("data scrubber: %s skipped. The sensitive word must "+
			// 	"contain only alphanumeric characters, underscores or wildcards ('*')", word)
			continue
		}

		if word == "*" {
			// log.Warn("data scrubber: ignoring wildcard-only ('*') sensitive word as it is not supported")
			continue
		}

		originalRunes := []rune(word)
		var enhancedWord bytes.Buffer
		valid := true
		for i, rune := range originalRunes {
			if rune == '*' {
				if i == len(originalRunes)-1 {
					enhancedWord.WriteString("[^ =:]*")
				} else if originalRunes[i+1] == '*' {
					// log.Warnf("data scrubber: %s skipped. The sensitive word "+
					// 	"must not contain two consecutives '*'", word)
					valid = false
					break
				} else {
					enhancedWord.WriteString("[^\\s=:$/]*")
				}
			} else {
				enhancedWord.WriteString(string(rune))
			}
		}

		if !valid {
			continue
		}

		pattern := "(?P<key>( +| -{1,2})(?i)" + enhancedWord.String() + ")(?P<delimiter> +|=|:)(?P<value>(\"([^\"]*)\")|('([^']*)')|[^\\s]*)"
		r, err := regexp.Compile(pattern)
		if err == nil {
			compiledRegexps = append(compiledRegexps, DataScrubberPattern{
				FastCheck: wordToFastChecker(word),
				Re:        r,
			})
		} else {
			// log.Warnf("data scrubber: %s skipped. It couldn't be compiled into a regex expression", word)
		}
	}

	return compiledRegexps
}

// wordToFastChecker returns a string that can be used to do a first fast lookup before doing the full
// regex search
// for example `wordToFastChecker("*aa*bbb*") = "bbb"`
// if no string is found, it returns ""
func wordToFastChecker(word string) string {
	bestLen := 0
	best := ""

	for _, sub := range strings.Split(word, "*") {
		if len(sub) > bestLen {
			bestLen = len(sub)
			best = sub
		}
	}

	return strings.ToLower(best)
}
