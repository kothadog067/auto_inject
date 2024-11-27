package configurablepolicies

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"

	"github.com/datadog/preload_go/configurablepolicies/pb"
)

func TestMatch(t *testing.T) {
	type testCase struct {
		name             string
		policies         *pb.Policies
		properties       *ProcessProperties
		expectedDecision Decision
		expectedErr      string
	}

	processProperties := &ProcessProperties{
		Exe:  "/usr/bin/python3.10",
		Args: []string{"python", "app.py", "arg1", "arg2"},
	}

	testCases := []testCase{
		{
			name:             "empty_policies",
			policies:         &pb.Policies{},
			expectedDecision: Default,
		},
		{
			name: "empty_policies_v1",
			policies: &pb.Policies{
				Version:  pb.Version_VersionV1,
				Policies: &pb.Policies_V1Policies{V1Policies: &pb.V1Policies{}},
			},
			expectedDecision: Deny,
		},
		{
			name: "policies_fallback_default",
			policies: &pb.Policies{
				Version: pb.Version_VersionV1,
				Policies: &pb.Policies_V1Policies{V1Policies: &pb.V1Policies{
					InstrumentDefaultSupportedProcesses: true,
				}},
			},
			expectedDecision: Default,
		},
		{
			name: "empty_policies_deny",
			policies: &pb.Policies{Version: pb.Version_VersionV1,
				Policies: &pb.Policies_V1Policies{V1Policies: &pb.V1Policies{
					InstrumentDefaultSupportedProcesses: false,
				}}},
			expectedDecision: Deny,
		},
		{
			name: "allowlist_executable_exact_fallback_default",
			policies: &pb.Policies{Version: pb.Version_VersionV1,
				Policies: &pb.Policies_V1Policies{V1Policies: &pb.V1Policies{
					InstrumentDefaultSupportedProcesses: true,
					Instrument: &pb.ProcessMatcherList{
						Match: []*pb.ProcessMatcher{
							{
								Match: pb.Match_Exact,
								Property: &pb.Property{Property: &pb.Property_Executable{
									Executable: []byte("/usr/bin/python3.10"),
								}},
							},
						},
					},
				}}},
			properties:       processProperties,
			expectedDecision: Allow,
		},
		{
			name: "allowlist_executable_exact_fallback_deny",
			policies: &pb.Policies{
				Version: pb.Version_VersionV1,
				Policies: &pb.Policies_V1Policies{V1Policies: &pb.V1Policies{
					InstrumentDefaultSupportedProcesses: false,
					Instrument: &pb.ProcessMatcherList{
						Match: []*pb.ProcessMatcher{
							{
								Match: pb.Match_Exact,
								Property: &pb.Property{Property: &pb.Property_Executable{
									Executable: []byte("/usr/bin/python3.10"),
								},
								},
							},
						},
					},
				}},
			},
			properties:       processProperties,
			expectedDecision: Allow,
		},
		{
			name: "denylist_executable_prefix",
			policies: &pb.Policies{
				Version: pb.Version_VersionV1,
				Policies: &pb.Policies_V1Policies{V1Policies: &pb.V1Policies{
					InstrumentDefaultSupportedProcesses: true,
					Deny: &pb.ProcessMatcherList{
						Match: []*pb.ProcessMatcher{
							{
								Match: pb.Match_Prefix,
								Property: &pb.Property{Property: &pb.Property_Executable{
									Executable: []byte("/usr/bin/"),
								}},
							},
						},
					},
				}},
			},
			properties:       processProperties,
			expectedDecision: Deny,
		},
		{
			name: "allowlist_matches_before_deny_list",
			policies: &pb.Policies{
				Version: pb.Version_VersionV1,
				Policies: &pb.Policies_V1Policies{V1Policies: &pb.V1Policies{
					InstrumentDefaultSupportedProcesses: true,
					Instrument: &pb.ProcessMatcherList{
						Match: []*pb.ProcessMatcher{
							{
								Match: pb.Match_Exact,
								Property: &pb.Property{Property: &pb.Property_Executable{
									Executable: []byte("/usr/bin/python3.10"),
								}},
							},
						},
					},
					Deny: &pb.ProcessMatcherList{
						Match: []*pb.ProcessMatcher{
							{
								Match: pb.Match_Exact,
								Property: &pb.Property{Property: &pb.Property_Executable{
									Executable: []byte("/usr/bin/python3.10"),
								}},
							},
						},
					},
				}},
			},
			properties:       processProperties,
			expectedDecision: Allow,
		},
		{
			name: "deny_list_after_allow_list_fallthrough",
			policies: &pb.Policies{
				Version: pb.Version_VersionV1,
				Policies: &pb.Policies_V1Policies{V1Policies: &pb.V1Policies{
					InstrumentDefaultSupportedProcesses: true,
					Instrument: &pb.ProcessMatcherList{
						Match: []*pb.ProcessMatcher{
							{
								Match: pb.Match_Exact,
								Property: &pb.Property{Property: &pb.Property_Executable{
									Executable: []byte("/usr/bin/python3.5"),
								}},
							},
							{
								Match: pb.Match_Exact,
								Property: &pb.Property{Property: &pb.Property_Executable{
									Executable: []byte("/usr/bin/python3.6"),
								}},
							},
						},
					},
					Deny: &pb.ProcessMatcherList{
						Match: []*pb.ProcessMatcher{
							{
								Match: pb.Match_Prefix,
								Property: &pb.Property{Property: &pb.Property_CommandLine{
									CommandLine: &pb.BytesList{
										Entry: [][]byte{
											[]byte("python"),
											[]byte("app.py"),
										},
									},
								}},
							},
						},
					},
				}},
			},
			properties:       processProperties,
			expectedDecision: Deny,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			policiesBytes, err := proto.Marshal(testCase.policies)
			assert.NoError(t, err)
			decision, err := MatchPolicies(ProtobufPolicies{policiesBytes}, testCase.properties)
			if testCase.expectedErr != "" {
				assert.ErrorContains(t, err, testCase.expectedErr)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, testCase.expectedDecision, decision)
		})
	}
}

func TestMatchProperties(t *testing.T) {
	type testCase struct {
		name            string
		matchers        []*pb.ProcessMatcher
		properties      *ProcessProperties
		expectedMatched bool
		expectedErr     string
	}

	processProperties := &ProcessProperties{
		Exe:  "/usr/bin/python3.10",
		Args: []string{"python", "app.py", "arg1", "arg2"},
	}

	testCases := []testCase{
		{
			name:            "empty_no_match",
			matchers:        []*pb.ProcessMatcher{},
			properties:      processProperties,
			expectedMatched: false,
		},
		{
			name: "exe_exact_match",
			matchers: []*pb.ProcessMatcher{
				{Property: &pb.Property{Property: &pb.Property_Executable{
					Executable: []byte("/usr/bin/python3.10"),
				}}, Match: pb.Match_Exact},
			},
			properties:      processProperties,
			expectedMatched: true,
		},
		{
			name: "exe_exact_no_match",
			matchers: []*pb.ProcessMatcher{
				{Property: &pb.Property{Property: &pb.Property_Executable{
					Executable: []byte("/usr/bin/python3.1"),
				}}, Match: pb.Match_Exact},
			},
			properties:      processProperties,
			expectedMatched: false,
		},
		{
			name: "exe_prefix_match",
			matchers: []*pb.ProcessMatcher{
				{Property: &pb.Property{Property: &pb.Property_Executable{
					Executable: []byte("/usr/bin/python3.1"),
				}}, Match: pb.Match_Prefix},
			},
			properties:      processProperties,
			expectedMatched: true,
		},
		{
			name: "exe_prefix_no_match",
			matchers: []*pb.ProcessMatcher{
				{Property: &pb.Property{Property: &pb.Property_Executable{
					Executable: []byte("/usr/bin/python3.11"),
				}}, Match: pb.Match_Prefix},
			},
			properties:      processProperties,
			expectedMatched: false,
		},
		{
			name: "command_exact_match",
			matchers: []*pb.ProcessMatcher{
				{Property: &pb.Property{Property: &pb.Property_CommandLine{
					CommandLine: &pb.BytesList{Entry: [][]byte{
						[]byte("python"), []byte("app.py"), []byte("arg1"), []byte("arg2"),
					}},
				}}, Match: pb.Match_Exact},
			},
			properties:      processProperties,
			expectedMatched: true,
		},
		{
			name: "command_exact_no_match",
			matchers: []*pb.ProcessMatcher{
				{Property: &pb.Property{Property: &pb.Property_CommandLine{
					CommandLine: &pb.BytesList{Entry: [][]byte{
						[]byte("python"), []byte("app.py"), []byte("arg1"), []byte("arg3"),
					}},
				}}, Match: pb.Match_Exact},
			},
			properties:      processProperties,
			expectedMatched: false,
		},
		{
			name: "command_exact_no_match_too_short",
			matchers: []*pb.ProcessMatcher{
				{Property: &pb.Property{Property: &pb.Property_CommandLine{
					CommandLine: &pb.BytesList{Entry: [][]byte{
						[]byte("python"), []byte("app.py"), []byte("arg1"),
					}},
				}}, Match: pb.Match_Exact},
			},
			properties:      processProperties,
			expectedMatched: false,
		},
		{
			name: "command_exact_no_match_too_long",
			matchers: []*pb.ProcessMatcher{
				{Property: &pb.Property{Property: &pb.Property_CommandLine{
					CommandLine: &pb.BytesList{Entry: [][]byte{
						[]byte("python"), []byte("app.py"), []byte("arg1"), []byte("arg2"), []byte("arg3"),
					}},
				}}, Match: pb.Match_Exact},
			},
			properties:      processProperties,
			expectedMatched: false,
		},
		{
			name: "command_prefix_match",
			matchers: []*pb.ProcessMatcher{
				{Property: &pb.Property{Property: &pb.Property_CommandLine{
					CommandLine: &pb.BytesList{Entry: [][]byte{
						[]byte("python"), []byte("app.py"), []byte("arg1"), []byte("arg2"),
					}},
				}}, Match: pb.Match_Prefix},
			},
			properties:      processProperties,
			expectedMatched: true,
		},
		{
			name: "command_prefix_match_less_args",
			matchers: []*pb.ProcessMatcher{
				{Property: &pb.Property{Property: &pb.Property_CommandLine{
					CommandLine: &pb.BytesList{Entry: [][]byte{
						[]byte("python"), []byte("app.py"), []byte("arg1"),
					}},
				}}, Match: pb.Match_Prefix},
			},
			properties:      processProperties,
			expectedMatched: true,
		},
		{
			name: "command_prefix_match_less_args_partial",
			matchers: []*pb.ProcessMatcher{
				{Property: &pb.Property{Property: &pb.Property_CommandLine{
					CommandLine: &pb.BytesList{Entry: [][]byte{
						[]byte("python"), []byte("app.py"), []byte("arg"),
					}},
				}}, Match: pb.Match_Prefix},
			},
			properties:      processProperties,
			expectedMatched: true,
		},
		{
			name: "command_prefix_match_less_args_partial_2",
			matchers: []*pb.ProcessMatcher{
				{Property: &pb.Property{Property: &pb.Property_CommandLine{
					CommandLine: &pb.BytesList{Entry: [][]byte{
						[]byte("python"), []byte("app.py"), []byte("arg1"), []byte("arg"),
					}},
				}}, Match: pb.Match_Prefix},
			},
			properties:      processProperties,
			expectedMatched: true,
		},
		{
			name: "command_prefix_no_match",
			matchers: []*pb.ProcessMatcher{
				{Property: &pb.Property{Property: &pb.Property_CommandLine{
					CommandLine: &pb.BytesList{Entry: [][]byte{
						[]byte("python"), []byte("app.py"), []byte("arg1"), []byte("arg2"), []byte("arg3"),
					}},
				}}, Match: pb.Match_Prefix},
			},
			properties:      processProperties,
			expectedMatched: false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			processMatchersBytes, err := proto.Marshal(&pb.ProcessMatcherList{
				Match: testCase.matchers,
			})
			assert.NoError(t, err)
			matched, err := matchProcessMatcherList(processMatchersBytes, testCase.properties)
			if testCase.expectedErr != "" {
				assert.ErrorContains(t, err, testCase.expectedErr)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, testCase.expectedMatched, matched)
		})
	}
}
