package enablement

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

//go:generate go run github.com/tinylib/msgp -io=false |

type EnablementRules struct {
	Version  string   `json:"version" msg:"version"`
	Rules    []Rule   `json:"rules" msg:"rules"`
	Default  string   `json:"default" msg:"default"`
	HostTags []string `json:"host_tags" msg:"host_tags"`
}

type Rule struct {
	Outcome    string      `json:"outcome" msg:"outcome"`
	Conditions []Condition `json:"conditions" msg:"conditions"`
}

type Condition struct {
	Negate   bool     `json:"negate" msg:"negate"`
	Property string   `json:"property" msg:"property"`
	Operator Operator `json:"operator" msg:"operator"`
}

type Operator struct {
	Type            string `json:"type" msg:"type"`
	Value           string `json:"value" msg:"value"`
	CaseInsensitive bool   `json:"case_insensitive" msg:"case_insensitive"`
}

type MatchKeys struct {
	Executable       string
	Args             []string // without arg0
	ArgCmdline       string   // escaped merged args (without arg0)
	Envs             []string
	DetectedLanguage string
	Tags             []string
}

// Outcome values
const (
	Block = "block"
	Allow = "allow"
)

const (
	ExactMatch    = "exact_match"
	PrefixMatch   = "prefix_match"
	SuffixMatch   = "suffix_match"
	WildcardMatch = "wildcard_match"
)

const (
	ExeFilename      = "exe_filename"
	ExePath          = "exe_path"
	EnvVariable      = "env_variable"
	Argument         = "argument"
	Arguments        = "arguments"
	DetectedLanguage = "detected_language"
	TagPrefix        = "tag:"
)

func ReadRules(path string) (*EnablementRules, error) {
	f, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rulesBytes, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	rules := new(EnablementRules)
	_, err = rules.UnmarshalMsg(rulesBytes)
	if err != nil {
		return nil, err
	}
	return rules, nil
}

func EnableInjection(rules *EnablementRules, matchKeys *MatchKeys) (EnablementDecision, error) {
	if rules.Version != "1" {
		return NoMatch, fmt.Errorf("invalid error version '%v'", rules.Version)
	}
	for i := range rules.Rules {
		rule := &rules.Rules[i]
		match, err := matchRule(rule, matchKeys, rules.HostTags)
		if err != nil {
			return NoMatch, err
		}
		if match != NoMatch {
			return match, nil
		}
	}
	return matchOutcome(rules.Default)
}

type EnablementDecision uint8

const (
	NoMatch EnablementDecision = iota
	MatchAllow
	MatchBlock
)

func (d EnablementDecision) String() string {
	switch d {
	case NoMatch:
		return "NoMatch"
	case MatchAllow:
		return "MatchAllow"
	case MatchBlock:
		return "MatchBlock"
	}
	return "UnrecognizedValue"
}

func matchOutcome(outcome string) (EnablementDecision, error) {
	switch outcome {
	case "", Allow:
		return MatchAllow, nil
	case Block:
		return MatchBlock, nil
	}
	return NoMatch, fmt.Errorf("invalid outcome value '%v'", outcome)
}

func matchRule(rule *Rule, matchKeys *MatchKeys, hostTags []string) (EnablementDecision, error) {
	for i := range rule.Conditions {
		match, err := matchCondition(&rule.Conditions[i], matchKeys, hostTags)
		if err != nil {
			return NoMatch, err
		}
		if !match {
			return NoMatch, nil
		}
	}
	return matchOutcome(rule.Outcome)
}

func matchCondition(cond *Condition, matchKeys *MatchKeys, hostTags []string) (match bool, err error) {
	// TODO extract flags, app entrypoints for languages
	switch cond.Property {
	case ExeFilename:
		value := filepath.Base(matchKeys.Executable)
		match, err = matchOperator(&cond.Operator, value)
		goto negate
	case ExePath:
		value := matchKeys.Executable
		match, err = matchOperator(&cond.Operator, value)
		goto negate
	case DetectedLanguage:
		value := matchKeys.DetectedLanguage
		match, err = matchOperator(&cond.Operator, value)
		goto negate
	case Arguments:
		value := matchKeys.ArgCmdline
		match, err = matchOperator(&cond.Operator, value)
		goto negate
	case EnvVariable:
		values := matchKeys.Envs
		match, err = matchOperatorOneOf(&cond.Operator, values)
		goto negate
	case Argument:
		if len(matchKeys.Args) == 0 {
			goto negate
		}
		values := matchKeys.Args[1:]
		match, err = matchOperatorOneOf(&cond.Operator, values)
		goto negate
	}

	if key, found := strings.CutPrefix(cond.Property, TagPrefix); found {
		for _, tag := range append(hostTags, matchKeys.Tags...) {
			tagKey, value, _ := strings.Cut(tag, ":") // tags can have no value, thus no colon
			if tagKey == key {
				match, err = matchOperator(&cond.Operator, value)
				if err != nil || match {
					// it's possible to have multiple tags with the same key:
					// if we don't match on this one we may match the next
					goto negate
				}
			}
		}
	}

	// If the property is unknown, we don't match but don't consider it an error
negate:
	if err != nil {
		return false, err
	}
	return match != cond.Negate, nil
}

func matchOperatorOneOf(op *Operator, values []string) (bool, error) {
	for _, v := range values {
		match, err := matchOperator(op, v)
		if err != nil {
			return false, err
		}
		if match {
			return true, nil
		}
	}
	return false, nil
}

func matchOperator(op *Operator, value string) (bool, error) {
	switch op.Type {
	case ExactMatch:
		if op.CaseInsensitive {
			return strings.EqualFold(value, op.Value), nil
		} else {
			return value == op.Value, nil
		}
	case PrefixMatch:
		search := op.Value
		s := value
		if op.CaseInsensitive {
			search = strings.ToLower(search)
			s = strings.ToLower(s)
		}
		return strings.HasPrefix(s, search), nil
	case SuffixMatch:
		search := op.Value
		s := value
		if op.CaseInsensitive {
			search = strings.ToLower(search)
			s = strings.ToLower(s)
		}
		return strings.HasSuffix(s, search), nil
	case WildcardMatch:
		search := op.Value
		s := value
		if op.CaseInsensitive {
			search = strings.ToLower(search)
			s = strings.ToLower(s)
		}
		return wildcardMatch(search, s), nil
	}
	return false, fmt.Errorf("invalid operator type '%v'", op.Type)
}

func wildcardMatch(needle string, haystack string) bool {
	var pat string

	needleIdx := 0
	haystackIdx := 0
	for needleIdx < len(needle) {
		if needle[needleIdx] == '*' {
			for needleIdx < len(needle) && needle[needleIdx] == '*' {
				needleIdx += 1
			}
			if needleIdx == len(needle) {
				return true
			}
			pat, needleIdx = nextPat(needle, needleIdx)
			pos := strings.Index(haystack[haystackIdx:], pat)
			if pos == -1 {
				return false
			}
			haystackIdx += pos + len(pat)

		} else {
			pat, needleIdx = nextPat(needle, needleIdx)
			pos := strings.Index(haystack[haystackIdx:], pat)
			if pos == -1 {
				return false
			}
			haystackIdx += pos + len(pat)
		}
	}
	return haystackIdx == len(haystack)
}

func BuildTags(envs []string) []string {
	m := []string{}
	for _, env := range envs {
		if tags, found := strings.CutPrefix(env, "DD_TAGS"); found {
			var tag string
			for tags != "" {
				tag, tags, _ = strings.Cut(tags, ",")
				m = append(m, tag)
			}
		}
	}
	return m
}

func nextPat(needle string, needleIdx int) (string, int) {
	start := needleIdx
	needsUnescaping := false
	escaped := false
	for needleIdx < len(needle) && (needle[needleIdx] != '*' || escaped) {
		needsUnescaping = needsUnescaping || escaped
		escaped = needle[needleIdx] == '\\' && !escaped
		needleIdx += 1
	}
	s := needle[start:needleIdx]

	escaped = false
	if needsUnescaping {
		buf := strings.Builder{}
		for i := 0; i < len(s); i++ {
			escaped = s[i] == '\\' && !escaped
			if !escaped {
				buf.WriteByte(s[i])
			}
		}
		return buf.String(), needleIdx
	}
	return s, needleIdx
}
