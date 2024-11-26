package configurablepolicies

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"google.golang.org/protobuf/proto"
	"gopkg.in/yaml.v3"

	"github.com/datadog/preload_go/configurablepolicies/pb"
)

const RawPoliciesPath string = "/etc/datadog-agent/inject/policies.yaml"
const CompiledPoliciesPath string = "/etc/datadog-agent/inject/policies.binpb"
const TmpCompiledPoliciesPath string = "/etc/datadog-agent/inject/policies.binpb.tmp"

type YamlPolicies struct {
	Version                             string           `yaml:"version"`
	InstrumentDefaultSupportedProcesses *bool            `yaml:"instrument_default_supported_processes"`
	Deny                                []ProcessMatcher `yaml:"deny"`
	Instrument                          []ProcessMatcher `yaml:"instrument"`
}

type ProcessMatcher struct {
	Match string `yaml:"match"`
	// Either Executable or CommandLine but not both
	Executable  *string   `yaml:"executable"`
	CommandLine *[]string `yaml:"command_line"`
}

func CompilePolicies() error {
	yamlBytes, err := readFile(RawPoliciesPath)
	if err != nil {
		return err
	}

	pbBytes, err := compilePolicies(yamlBytes)
	if err != nil {
		return err
	}
	return saveFileAtomically(pbBytes, TmpCompiledPoliciesPath, CompiledPoliciesPath)
}

func readFile(src string) ([]byte, error) {
	rawFile, err := os.Open(src)
	if err != nil {
		return nil, fmt.Errorf("failed to open policies file at %v: %w", RawPoliciesPath, err)
	}
	defer rawFile.Close()

	b, err := io.ReadAll(rawFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read policies file at %v: %w", RawPoliciesPath, err)
	}
	return b, nil
}

func saveFileAtomically(content []byte, tmpDst string, dst string) error {
	defer os.Remove(tmpDst)
	tmpFile, err := os.OpenFile(tmpDst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to open temp policies file at %v: %w", tmpDst, err)
	}
	defer tmpFile.Close()

	if _, err = tmpFile.Write(content); err != nil {
		return fmt.Errorf("failed to write temp policies file at %v: %w", tmpDst, err)
	}
	if err = tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close temp policies file at %v: %w", tmpDst, err)
	}
	if err = os.Rename(tmpDst, dst); err != nil {
		return fmt.Errorf("failed to move temp policies file at %v to %v: %w", tmpDst, dst, err)
	}
	return nil
}

func compilePolicies(yamlBytes []byte) (pbBytes []byte, err error) {
	if len(yamlBytes) >= int(MaxPoliciesSize) {
		return nil, fmt.Errorf("invalid yaml policies file at %v: file too big, it should be under 2Mib", RawPoliciesPath)
	}
	yamlPolicies := YamlPolicies{}
	dec := yaml.NewDecoder(bytes.NewReader(yamlBytes))
	dec.KnownFields(true)
	if err = dec.Decode(&yamlPolicies); err != nil && err != io.EOF {
		return nil, fmt.Errorf("couldn't deserialize invalid yaml policies file at %v: %w", RawPoliciesPath, err)
	}
	pbPolicies, err := yamlPoliciesToPb(&yamlPolicies)
	if err != nil {
		return nil, fmt.Errorf("invalid policies file at %v: %w", RawPoliciesPath, err)
	}
	pbSize := proto.Size(pbPolicies)
	if pbSize >= int(MaxPoliciesSize) {
		return nil, fmt.Errorf("invalid policies file at %v: file too big", RawPoliciesPath)
	}
	pbBytes, err = proto.Marshal(pbPolicies)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize protobuf file: %w", err)
	}
	return pbBytes, nil
}

func yamlPoliciesToPb(yamlPolicies *YamlPolicies) (*pb.Policies, error) {
	if yamlPolicies.Version != "1" {
		return nil, fmt.Errorf("invalid 'version' field, got '%v', expected '1'", yamlPolicies.Version)
	}
	v1Policies := &pb.V1Policies{}
	if yamlPolicies.InstrumentDefaultSupportedProcesses == nil || *yamlPolicies.InstrumentDefaultSupportedProcesses {
		v1Policies.InstrumentDefaultSupportedProcesses = true
	} else {
		v1Policies.InstrumentDefaultSupportedProcesses = false
	}

	var err error
	if v1Policies.Instrument, err = yamlMatcherListToPb(yamlPolicies.Instrument); err != nil {
		return nil, fmt.Errorf("invalid 'allow' field: %w", err)

	}
	if v1Policies.Deny, err = yamlMatcherListToPb(yamlPolicies.Deny); err != nil {
		return nil, fmt.Errorf("invalid 'deny' field: %w", err)
	}
	return &pb.Policies{Policies: &pb.Policies_V1Policies{V1Policies: v1Policies}, Version: pb.Version_VersionV1}, nil

}

func yamlMatcherListToPb(yamlProcessMatchers []ProcessMatcher) (*pb.ProcessMatcherList, error) {
	pbProcessMatchers := []*pb.ProcessMatcher{}
	for _, yamlProcessMatcher := range yamlProcessMatchers {
		pbProcessMatcher := &pb.ProcessMatcher{}
		switch yamlProcessMatcher.Match {
		case "exact":
			pbProcessMatcher.Match = pb.Match_Exact
		case "prefix":
			pbProcessMatcher.Match = pb.Match_Prefix
		default:
			return nil, fmt.Errorf("invalid 'match' field, got %v, expected one of 'exact' or 'prefix'", yamlProcessMatcher.Match)
		}
		switch {
		case (yamlProcessMatcher.Executable == nil && yamlProcessMatcher.CommandLine == nil) ||
			(yamlProcessMatcher.Executable != nil && yamlProcessMatcher.CommandLine != nil):
			return nil, fmt.Errorf("invalid 'executable' and 'commandline' field, only one should be defined")
		case yamlProcessMatcher.Executable != nil:
			pbProcessMatcher.Property = &pb.Property{Property: &pb.Property_Executable{
				Executable: []byte(*yamlProcessMatcher.Executable),
			}}
		case yamlProcessMatcher.CommandLine != nil:
			pbCommandLine := [][]byte{}
			for _, arg := range *yamlProcessMatcher.CommandLine {
				pbCommandLine = append(pbCommandLine, []byte(arg))
			}
			pbProcessMatcher.Property = &pb.Property{Property: &pb.Property_CommandLine{CommandLine: &pb.BytesList{
				Entry: pbCommandLine,
			}}}
		}
		pbProcessMatchers = append(pbProcessMatchers, pbProcessMatcher)
	}
	return &pb.ProcessMatcherList{Match: pbProcessMatchers}, nil
}
