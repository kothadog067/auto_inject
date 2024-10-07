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
		expectedDecision bool
		expectedErr      string
	}
	var testCases []testCase = []testCase{
		{
			name: "default_allow",
			rules: &EnablementRules{
				Version: "1",
			},
			matchKeys:        &MatchKeys{},
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "default_block",
			rules: &EnablementRules{
				Version: "1",
				Default: "block",
			},
			matchKeys:        &MatchKeys{},
			expectedDecision: false, expectedErr: "",
		},
		{
			name: "default_format_error",
			rules: &EnablementRules{
				Version: "1",
				Default: "foo",
			},
			matchKeys:        &MatchKeys{},
			expectedDecision: false, expectedErr: "invalid outcome value",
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
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "error_outcome_in_rule",
			rules: &EnablementRules{
				Version: "1",
				Rules: []Rule{
					{
						Outcome: "foo",
					},
				},
				Default: "block",
			},
			matchKeys:        &MatchKeys{},
			expectedDecision: false, expectedErr: "invalid outcome value",
		},
		{
			name: "one_condition_match",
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
			expectedDecision: false, expectedErr: "",
		},
		{
			name: "one_condition_no_match",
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
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "two_condition_no_match",
			rules: &EnablementRules{
				Version: "1",
				Rules: []Rule{
					{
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
				},
			},
			matchKeys: &MatchKeys{
				Executable:       "/bin/python2.8",
				DetectedLanguage: "python",
			},
			expectedDecision: true, expectedErr: "",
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
		expectedDecision bool
		expectedErr      string
	}
	var testCases []testCase = []testCase{
		{
			name: "two_conds",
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
			expectedDecision: true, expectedErr: "",
		},
		{
			name: "two_condition_negate_match",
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
			expectedDecision: false, expectedErr: "",
		},
	}
	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			actualDecision, actualErr := matchRule(test.rule, test.matchKeys)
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
