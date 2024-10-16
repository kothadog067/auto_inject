package enablement

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEnablementRules(t *testing.T) {
	type testCase struct {
		name             string
		rules            *EnablementRules
		matchKeys        *MatchKeys
		expectedDecision EnablementDecision
		expectedErr      string
	}
	var testCases []testCase = []testCase{
		{
			name: "invalid_version",
			rules: &EnablementRules{
				Version: "foo",
			},
			matchKeys:        &MatchKeys{},
			expectedDecision: NoMatch, expectedErr: "invalid error version 'foo'",
		},
		{
			name: "default_allow",
			rules: &EnablementRules{
				Version: "1",
			},
			matchKeys:        &MatchKeys{},
			expectedDecision: MatchAllow, expectedErr: "",
		},
		{
			name: "default_block",
			rules: &EnablementRules{
				Version: "1",
				Default: "block",
			},
			matchKeys:        &MatchKeys{},
			expectedDecision: MatchBlock, expectedErr: "",
		},
		{
			name: "default_format_error",
			rules: &EnablementRules{
				Version: "1",
				Default: "foo",
			},
			matchKeys:        &MatchKeys{},
			expectedDecision: NoMatch, expectedErr: "invalid outcome value",
		},
		{
			name: "empty_conditions_match",
			rules: &EnablementRules{
				Version: "1",
				Rules: []Rule{
					{
						Outcome: "allow",
					},
				},
				Default: "block",
			},
			matchKeys:        &MatchKeys{},
			expectedDecision: MatchAllow, expectedErr: "",
		},
		{
			name: "one_rule_match",
			rules: &EnablementRules{
				Version: "1",
				Rules: []Rule{
					{
						Conditions: []Condition{
							{
								Property: "exe_path",
								Operator: Operator{
									Type:  "exact_match",
									Value: "/bin/python2.7",
								},
							},
						},
						Outcome: "block",
					},
				},
			},
			matchKeys: &MatchKeys{
				Executable: "/bin/python2.7",
			},
			expectedDecision: MatchBlock, expectedErr: "",
		},
		{
			name: "one_rule_no_match",
			rules: &EnablementRules{
				Version: "1",
				Rules: []Rule{
					{
						Conditions: []Condition{
							{
								Property: "exe_path",
								Operator: Operator{
									Type:  "exact_match",
									Value: "/bin/python2.7",
								},
							},
						},
						Outcome: "block",
					},
				},
			},
			matchKeys: &MatchKeys{
				Executable: "/bin/true",
			},
			expectedDecision: MatchAllow, expectedErr: "",
		},
		{
			name: "multiple_rules_match",
			rules: &EnablementRules{
				Version: "1",
				Rules: []Rule{
					{
						Conditions: []Condition{
							{
								Property: "exe_path",
								Operator: Operator{
									Type:  "exact_match",
									Value: "/bin/python2.7",
								},
							},
						},
						Outcome: "allow",
					},
					{
						Conditions: []Condition{
							{
								Property: "detected_language",
								Operator: Operator{
									Type:  "exact_match",
									Value: "python",
								},
							},
						},
						Outcome: "allow",
					},
					{
						Conditions: []Condition{
							{
								Property: "exe_path",
								Operator: Operator{
									Type:  "exact_match",
									Value: "/bin/true",
								},
							},
						},
						Outcome: "block",
					},
				},
			},
			matchKeys: &MatchKeys{
				Executable: "/bin/true",
			},
			expectedDecision: MatchBlock, expectedErr: "",
		},
		{
			name: "rule_match_error",
			rules: &EnablementRules{
				Version: "1",
				Rules: []Rule{
					{
						Conditions: []Condition{
							{
								Property: "exe_path",
								Operator: Operator{
									Type:  "exact_match",
									Value: "/bin/true",
								},
							},
						},
						Outcome: "foo",
					},
				},
			},
			matchKeys: &MatchKeys{
				Executable: "/bin/true",
			},
			expectedDecision: NoMatch, expectedErr: "invalid outcome value",
		},
	}
	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			actualDecision, actualErr := EnableInjection(test.rules, test.matchKeys)
			assert.Equal(t, test.expectedDecision, actualDecision)
			if test.expectedErr == "" {
				assert.NoError(t, actualErr)
			} else {
				assert.ErrorContains(t, actualErr, test.expectedErr)
			}
		})
	}
}

func TestMatchRule(t *testing.T) {
	type testCase struct {
		name             string
		rule             *Rule
		matchKeys        *MatchKeys
		expectedDecision EnablementDecision
		expectedErr      string
	}
	var testCases []testCase = []testCase{
		{
			name: "empty_conditions_allow",
			rule: &Rule{
				Conditions: []Condition{},
				Outcome:    "allow",
			},
			matchKeys:        &MatchKeys{},
			expectedDecision: MatchAllow, expectedErr: "",
		},
		{
			name: "empty_conditions_block",
			rule: &Rule{
				Conditions: []Condition{},
				Outcome:    "block",
			},
			matchKeys:        &MatchKeys{},
			expectedDecision: MatchBlock, expectedErr: "",
		},
		{
			name: "error_outcome",
			rule: &Rule{
				Outcome: "foo",
			},
			matchKeys:        &MatchKeys{},
			expectedDecision: NoMatch, expectedErr: "invalid outcome value",
		},
		{
			name: "two_conditions",
			rule: &Rule{
				Conditions: []Condition{
					{
						Property: "exe_path",
						Operator: Operator{
							Type:  "exact_match",
							Value: "/bin/python2.7",
						},
					},
					{
						Property: "detected_language",
						Operator: Operator{
							Type:  "exact_match",
							Value: "python",
						},
					},
				},
				Outcome: "block",
			},
			matchKeys: &MatchKeys{
				Executable:       "/bin/python2.7",
				DetectedLanguage: "python",
			},
			expectedDecision: MatchBlock, expectedErr: "",
		},
		{
			name: "two_conditions_negate_match",
			rule: &Rule{
				Conditions: []Condition{
					{
						Property: "detected_language",
						Operator: Operator{
							Type:  "exact_match",
							Value: "python",
						},
					},
					{
						Property: "exe_path",
						Operator: Operator{
							Type:  "exact_match",
							Value: "/bin/python2.7",
						},
						Negate: true,
					},
				},
				Outcome: "block",
			},
			matchKeys: &MatchKeys{
				Executable:       "/bin/python2.7",
				DetectedLanguage: "python",
			},
			expectedDecision: NoMatch, expectedErr: "",
		},
		{
			name: "two_conditions_no_match",
			rule: &Rule{
				Conditions: []Condition{
					{
						Property: "detected_language",
						Operator: Operator{
							Type:  "exact_match",
							Value: "python",
						},
					},
					{
						Property: "exe_path",
						Operator: Operator{
							Type:  "exact_match",
							Value: "/bin/python2.7",
						},
					},
				},
				Outcome: "block",
			},
			matchKeys: &MatchKeys{
				Executable:       "/bin/python2.8",
				DetectedLanguage: "python",
			},
			expectedDecision: NoMatch, expectedErr: "",
		},
	}
	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			actualDecision, actualErr := matchRule(test.rule, test.matchKeys, []string{})
			assert.Equal(t, test.expectedDecision, actualDecision)
			if test.expectedErr == "" {
				assert.NoError(t, actualErr)
			} else {
				assert.ErrorContains(t, actualErr, test.expectedErr)
			}
		})

	}
}

func TestMatchConditionKey(t *testing.T) {
	type testCase struct {
		name             string
		condition        *Condition
		matchKeys        *MatchKeys
		expectedDecision bool
		expectedErr      string
	}
	matchKey := &MatchKeys{
		Executable:       "/bin/python3.12",
		DetectedLanguage: "python",
		Args: []string{
			"python",
			"app.py",
			"--hello",
		},
		ArgCmdline: "app.py --hello",
		Envs: []string{
			"FOO=BAR",
			"PATH=a:b:c",
		},
		Tags: []string{
			"env:prod",
		},
	}
	var testCases []testCase = []testCase{
		{
			name: "exe_path",
			condition: &Condition{
				Property: ExePath,
				Operator: Operator{
					Type:  ExactMatch,
					Value: "/bin/python3.12",
				},
			},
			matchKeys:        matchKey,
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "exe_path_negate",
			condition: &Condition{
				Property: ExePath,
				Negate:   true,
				Operator: Operator{
					Type:  ExactMatch,
					Value: "/bin/python3.12",
				},
			},
			matchKeys:        matchKey,
			expectedDecision: false, expectedErr: "",
		},
		{
			name: "exe_filename",
			condition: &Condition{
				Property: ExeFilename,
				Operator: Operator{
					Type:  ExactMatch,
					Value: "python3.12",
				},
			},
			matchKeys:        matchKey,
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "env_variable",
			condition: &Condition{
				Property: EnvVariable,
				Operator: Operator{
					Type:  ExactMatch,
					Value: "PATH=a:b:c",
				},
			},
			matchKeys:        matchKey,
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "arg",
			condition: &Condition{
				Property: Argument,
				Operator: Operator{
					Type:  ExactMatch,
					Value: "app.py",
				},
			},
			matchKeys:        matchKey,
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "no_arg_match",
			condition: &Condition{
				Property: Argument,
				Operator: Operator{
					Type:  ExactMatch,
					Value: "--versiob",
				},
			},
			matchKeys:        matchKey,
			expectedDecision: false, expectedErr: "",
		},
		{
			name: "all_args",
			condition: &Condition{
				Property: Arguments,
				Operator: Operator{
					Type:  ExactMatch,
					Value: "app.py --hello",
				},
			},
			matchKeys:        matchKey,
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "tag",
			condition: &Condition{
				Property: "tag:env",
				Operator: Operator{
					Type:  ExactMatch,
					Value: "prod",
				},
			},
			matchKeys:        matchKey,
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "tag_not_found",
			condition: &Condition{
				Property: "tag:cluster",
				Operator: Operator{
					Type:  ExactMatch,
					Value: "prod",
				},
			},
			matchKeys:        matchKey,
			expectedDecision: false, expectedErr: "",
		},
	}
	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			actualDecision, actualErr := matchCondition(test.condition, test.matchKeys, []string{})
			assert.Equal(t, test.expectedDecision, actualDecision)
			if test.expectedErr == "" {
				assert.NoError(t, actualErr)
			} else {
				assert.ErrorContains(t, actualErr, test.expectedErr)
			}
		})
	}
}

func TestMatchOperator(t *testing.T) {
	type testCase struct {
		name             string
		operator         *Operator
		value            string
		expectedDecision bool
		expectedErr      string
	}
	var testCases []testCase = []testCase{
		{
			name: "exact_match_simple",
			operator: &Operator{
				Type:  PrefixMatch,
				Value: "foo",
			}, value: "foo",
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "exact_match_case_insensitive",
			operator: &Operator{
				Type:            ExactMatch,
				Value:           "FoO",
				CaseInsensitive: true,
			}, value: "fOo",
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "prefix_match_simple",
			operator: &Operator{
				Type:  PrefixMatch,
				Value: "foo",
			}, value: "foobar",
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "prefix_match_case_insensitive",
			operator: &Operator{
				Type:            PrefixMatch,
				Value:           "FoO",
				CaseInsensitive: true,
			}, value: "fOoBar",
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "suffix_match_simple",
			operator: &Operator{
				Type:  SuffixMatch,
				Value: "bar",
			}, value: "foobar",
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "suffix_match_case_insensitive",
			operator: &Operator{
				Type:            SuffixMatch,
				Value:           "bAr",
				CaseInsensitive: true,
			}, value: "fOoBar",
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "wildcard_match_simple",
			operator: &Operator{
				Type:  WildcardMatch,
				Value: "*oba*",
			}, value: "foobar",
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "wildcard_match_case_insensitive",
			operator: &Operator{
				Type:            WildcardMatch,
				Value:           "*ObA*",
				CaseInsensitive: true,
			}, value: "fOoBar",
			expectedDecision: true, expectedErr: "",
		},
	}
	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			actualDecision, actualErr := matchOperator(test.operator, test.value)
			assert.Equal(t, test.expectedDecision, actualDecision)
			if test.expectedErr == "" {
				assert.NoError(t, actualErr)
			} else {
				assert.ErrorContains(t, actualErr, test.expectedErr)
			}
		})
	}
}

func TestWildcard(t *testing.T) {
	type testCase struct {
		inputNeedle   string
		inputHaystack string
		expected      bool
	}

	var testCases []testCase = []testCase{
		{"exact match", "exact match", true},
		{"exact match", "exact match fail", false},
		{"fail exact match", "exact match", false},
		{"prefix match*", "prefix match success", true},
		{"prefix match*", "prefix error match ", false},
		{"*suffix match", "sucess suffix match", true},
		{"*suffix match", "sucess suffix error", false},
		{"*match*with *stuff*", "this match is with a lot of stuff indeed", true},
		{"escaped\\*char", "escaped*char", true},
		{"escaped\\*char", "escaped char", false},
		{"*match*with *stu\\*ff*", "this match is with a lot of stu*ff escaped", true},
		// {"*match*with **stuff*", "this match is with a lot of *stuff escaped", true},
	}
	for i, test := range testCases {
		t.Run(fmt.Sprintf("Case_%v", i), func(t *testing.T) {
			actual := wildcardMatch(test.inputNeedle, test.inputHaystack)
			assert.Equal(t, test.expected, actual, test)
		})
	}
}
