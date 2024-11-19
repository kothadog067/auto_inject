package enablementrules

import (
	"fmt"
	"io"
	"os"

	"google.golang.org/protobuf/proto"
	"gopkg.in/yaml.v3"

	"github.com/datadog/preload_go/enablementrules/pb"
)

const RawRulesPath string = "/etc/datadog-agent/inject/rules.yaml"
const CompiledRulesPath string = "/etc/datadog-agent/inject/rules.binpb"
const TmpCompiledRulesPath string = "/etc/datadog-agent/inject/rules.binpb.tmp"

type YamlRules struct {
	Version  string           `yaml:"version"`
	Fallback string           `yaml:"fallback"`
	Deny     []ProcessMatcher `yaml:"deny"`
	Allow    []ProcessMatcher `yaml:"allow"`
}

type ProcessMatcher struct {
	Match string `yaml:"match"`
	// Either Executable or CommandLine but not both
	Executable  *string   `yaml:"executable"`
	CommandLine *[]string `yaml:"command_line"`
}

func CompileRules() error {
	yamlBytes, err := readFile(RawRulesPath)
	if err != nil {
		return err
	}

	pbBytes, err := compileRules(yamlBytes)
	if err != nil {
		return err
	}
	return saveFileAtomically(pbBytes, TmpCompiledRulesPath, CompiledRulesPath)
}

func readFile(src string) ([]byte, error) {
	rawFile, err := os.Open(src)
	if err != nil {
		return nil, fmt.Errorf("failed to open rules file at %v: %w", RawRulesPath, err)
	}
	defer rawFile.Close()

	b, err := io.ReadAll(rawFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read rules file at %v: %w", RawRulesPath, err)
	}
	return b, nil
}

func saveFileAtomically(content []byte, tmpDst string, dst string) error {
	tmpFile, err := os.OpenFile(tmpDst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to open temp rules file at %v: %w", tmpDst, err)
	}
	defer tmpFile.Close()

	if _, err = tmpFile.Write(content); err != nil {
		return fmt.Errorf("failed to write temp rules file at %v: %w", tmpDst, err)
	}
	if err = tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close temp rules file at %v: %w", tmpDst, err)
	}
	if err = os.Link(TmpCompiledRulesPath, CompiledRulesPath); err != nil {
		return fmt.Errorf("failed to move temp rules file at %v to %v: %w", tmpDst, dst, err)
	}
	return nil
}

func compileRules(yamlBytes []byte) (pbBytes []byte, err error) {
	if len(yamlBytes) >= int(MaxRulesSize) {
		return nil, fmt.Errorf("invalid yaml rules file at %v: file too big, it should be under 2Mib", RawRulesPath)
	}
	yamlRules := YamlRules{}
	if err = yaml.Unmarshal(yamlBytes, &yamlRules); err != nil {
		return nil, fmt.Errorf("invalid yaml rules file at %v: %w", RawRulesPath, err)
	}
	pbRules, err := yamlRulesToPb(&yamlRules)
	if err != nil {
		return nil, fmt.Errorf("invalid rules file at %v: %w", RawRulesPath, err)
	}
	pbSize := proto.Size(pbRules)
	if pbSize >= int(MaxRulesSize) {
		return nil, fmt.Errorf("invalid rules file at %v: file too big", RawRulesPath)
	}
	pbBytes, err = proto.Marshal(pbRules)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize protobuf file: %w", err)
	}
	return pbBytes, nil
}

func yamlRulesToPb(yamlRules *YamlRules) (*pb.Rules, error) {
	if yamlRules.Version != "1" {
		return nil, fmt.Errorf("invalid 'version' field, got '%v', expected '1'", yamlRules.Version)
	}
	v1Rules := &pb.V1Rules{}

	switch yamlRules.Fallback {
	case "", "default":
		v1Rules.Fallback = pb.Fallback_Default
	case "deny":
		v1Rules.Fallback = pb.Fallback_Deny
	default:
		return nil, fmt.Errorf("invalid 'fallback' field, got '%v', expected one of 'defaul' 'deny' or ''", yamlRules.Fallback)
	}
	var err error
	if v1Rules.Allow, err = yamlMatcherListToPb(yamlRules.Allow); err != nil {
		return nil, fmt.Errorf("invalid 'allow' field: %w", err)

	}
	if v1Rules.Deny, err = yamlMatcherListToPb(yamlRules.Deny); err != nil {
		return nil, fmt.Errorf("invalid 'deny' field: %w", err)
	}
	return &pb.Rules{Version: &pb.Rules_V1Rules{V1Rules: v1Rules}}, nil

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
