package configurablepolicies

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"

	"github.com/datadog/preload_go/configurablepolicies/pb"
)

func TestCompileRules(t *testing.T) {
	type testCase struct {
		name        string
		input       string
		expectedPb  *pb.Policies
		expectedErr string
	}
	var testCases = []testCase{
		{
			name:        "invalid_version",
			input:       ``,
			expectedErr: "invalid 'version' field, got '', expected '1'",
		},
		{
			name:        "invalid_key",
			input:       `verison: 1`,
			expectedErr: "couldn't deserialize invalid yaml policies file at /etc/datadog-agent/inject/policies.yaml: yaml: unmarshal errors:\n  line 1: field verison not found",
		},
		{
			name:  "version_empty",
			input: `version: 1`,
			expectedPb: &pb.Policies{
				Version: pb.Version_VersionV1,
				Policies: &pb.Policies_V1Policies{
					V1Policies: &pb.V1Policies{
						InstrumentDefaultSupportedProcesses: true,
						Instrument:                          &pb.ProcessMatcherList{},
						Deny:                                &pb.ProcessMatcherList{},
					},
				},
			},
		},
		{
			name: "rules",
			input: `
version: 1
instrument_default_supported_processes: false
deny:
- match: exact
  executable: /bin/true
instrument:
- match: prefix
  command_line: ["java", "-jar", "myjar.jar"]
`,
			expectedPb: &pb.Policies{
				Version: pb.Version_VersionV1,
				Policies: &pb.Policies_V1Policies{
					V1Policies: &pb.V1Policies{
						InstrumentDefaultSupportedProcesses: false,
						Instrument: &pb.ProcessMatcherList{Match: []*pb.ProcessMatcher{
							{Match: pb.Match_Prefix, Property: &pb.Property{Property: &pb.Property_CommandLine{
								CommandLine: &pb.BytesList{Entry: [][]byte{[]byte("java"), []byte("-jar"), []byte("myjar.jar")}},
							}}},
						}},
						Deny: &pb.ProcessMatcherList{Match: []*pb.ProcessMatcher{
							{Match: pb.Match_Exact, Property: &pb.Property{Property: &pb.Property_Executable{
								Executable: []byte("/bin/true"),
							}}},
						}},
					},
				},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			output, err := compilePolicies([]byte(testCase.input))
			if testCase.expectedErr != "" {
				assert.ErrorContains(t, err, testCase.expectedErr)
				return
			}
			assert.NoError(t, err)
			actualRules := &pb.Policies{}
			err = proto.Unmarshal(output, actualRules)
			assert.NoError(t, err)
			assert.True(t, proto.Equal(actualRules, testCase.expectedPb))
			t.Logf("%v", actualRules)
			t.Logf("%v", testCase.expectedPb)
		})
	}
}
