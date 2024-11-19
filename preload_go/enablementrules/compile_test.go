package enablementrules

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"

	"github.com/datadog/preload_go/enablementrules/pb"
)

func TestCompileRules(t *testing.T) {
	type testCase struct {
		name        string
		input       string
		expectedPb  *pb.Rules
		expectedErr string
	}
	var testCases = []testCase{
		{
			name:        "invalid_version",
			input:       ``,
			expectedErr: "invalid 'version' field, got '', expected '1'",
		},
		{
			name:  "version_empty",
			input: `version: 1`,
			expectedPb: &pb.Rules{
				Version: &pb.Rules_V1Rules{
					V1Rules: &pb.V1Rules{
						Fallback: pb.Fallback_Default,
						Allow:    &pb.ProcessMatcherList{},
						Deny:     &pb.ProcessMatcherList{},
					},
				},
			},
		},
		{
			name: "rules",
			input: `
version: 1
fallback: deny
deny:
- match: exact
  executable: /bin/true
allow:
- match: prefix
  command_line: ["java", "-jar", "myjar.jar"]
`,
			expectedPb: &pb.Rules{
				Version: &pb.Rules_V1Rules{
					V1Rules: &pb.V1Rules{
						Fallback: pb.Fallback_Deny,
						Allow: &pb.ProcessMatcherList{Match: []*pb.ProcessMatcher{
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
			output, err := compileRules([]byte(testCase.input))
			if testCase.expectedErr != "" {
				assert.ErrorContains(t, err, testCase.expectedErr)
				return
			}
			assert.NoError(t, err)
			actualRules := &pb.Rules{}
			err = proto.Unmarshal(output, actualRules)
			assert.NoError(t, err)
			assert.True(t, proto.Equal(actualRules, testCase.expectedPb))
			t.Logf("%v", actualRules)
			t.Logf("%v", testCase.expectedPb)
		})
	}
}
