// flatc -g  -o ../go/schema *.fbs

package main

import (
  "errors"
  "flag"
  "fmt"
  "os"
  "log"
  "github.com/BurntSushi/toml"
  //
  flatbuffers "github.com/google/flatbuffers/go"
  // Import the generated FlatBuffers schema packages
  //
  "dd-fbs/schema"
  wls "dd-fbs/schema/dd/wls"
)

func writeBufferToFile(buffer []byte, fileName string) {
  err := os.WriteFile(fileName, buffer, 0644)
 if err != nil {
   log.Fatalf("Failed to write buffer to file: %v", err)
 }
 fmt.Printf("Wrote %d bytes to: %s\n", len(buffer), fileName)
}

type Rule struct {
  Description string `toml:"description"`
  Expression  string `toml:"expression"`
}

// Config is a map of rule names to their Rule definitions
type Rules map[string]Rule

type PolicyBuilder struct {
  builder *flatbuffers.Builder
  offsets []flatbuffers.UOffsetT
}

func NewPolicyBuilder() *PolicyBuilder {
  return &PolicyBuilder{
    builder: flatbuffers.NewBuilder(1024),
    offsets:  make([]flatbuffers.UOffsetT, 0),
  }
}

func main() {
  // ./converter <RULES.toml> -o <OUT_DIR
  rules_file := flag.String("rules", "", "TOML rule files")
  output_file := flag.String("output", "policy.fb", "Location of the generated policy")
  flag.Parse()

  if _, err := os.Stat(*rules_file); err != nil {
    fmt.Printf("missing: %s\n", *rules_file)
    fmt.Fprintln(os.Stderr, err)
    os.Exit(1)
  }

  var rules Rules
  _, err := toml.DecodeFile(*rules_file, &rules)
  if err != nil {
    fmt.Fprintln(os.Stderr, err)
    os.Exit(1)
  }

  builder := NewPolicyBuilder()

  n_rules := len(rules)
  fmt.Printf("Found %d rules defined in %s\n", n_rules, *rules_file)

  i := 0
  for id, rule := range rules {
    i += 1
    fmt.Printf("[%d/%d] Processing rule \"%s\" \n", i, n_rules, id)
    ruleAst := parseLucene(rule.Expression)
    if err := addRule(builder, id, rule.Description, ruleAst); err != nil {
      fmt.Printf("Error: %s\n", err)
      os.Exit(1)
    }
  }

  buffer := schema.PoliciesCreate(builder.builder, builder.offsets)
  writeBufferToFile(buffer, *output_file)
  os.Exit(0)
}

func createStrEvaluatorNode(builder *flatbuffers.Builder, evaluatorId wls.StringEvaluators, value string, cmpp wls.CmpTypeSTR, description string) flatbuffers.UOffsetT {
	evaluator := schema.StrEvaluatorCreate(builder, evaluatorId, value, cmpp)
	node := schema.EvaluatorNodeCreate(builder, wls.EvaluatorTypeStrEvaluator, description, evaluator)
	return schema.NodeTypeWrapperCreate(builder, node, wls.NodeTypeEvaluatorNode)
}

func createNode(builder *flatbuffers.Builder, key string, value string) (flatbuffers.UOffsetT, error) {
  if (key == "process.name") {
	  return createStrEvaluatorNode(builder, wls.StringEvaluatorsPROCESS_EXE_PATH, value, wls.CmpTypeSTRCMP_PREFIX, "Check process is "+value), nil
  } else if (key == "runtime") {
	  return createStrEvaluatorNode(builder, wls.StringEvaluatorsRUNTIME_LANGUAGE, value, wls.CmpTypeSTRCMP_PREFIX, "Check runtime is "+value), nil
  } else if (key == "os") {
	  return createStrEvaluatorNode(builder, wls.StringEvaluatorsOS, value, wls.CmpTypeSTRCMP_PREFIX, "Check OS is "+value), nil
  }

  return 0, errors.New("unsupported")
}

func createConditionalNode(builder *flatbuffers.Builder, oper wls.BoolOperation, description string, nodes []flatbuffers.UOffsetT) flatbuffers.UOffsetT {
	nodeRoot := schema.CompositeNodeCreate(builder, oper, description, nodes)
	return schema.NodeTypeWrapperCreate(builder, nodeRoot, wls.NodeTypeCompositeNode)
}

func processAST(nodes *[]flatbuffers.UOffsetT, builder *flatbuffers.Builder, node Node) error {
  switch n:= node.(type) {
    case *TermNode:
      if leafNode, err := createNode(builder, n.Field, n.Value); err != nil {
        return err
      } else {
        *nodes = append(*nodes, leafNode)
        return nil
      }

    case *AndNode:
      var nn []flatbuffers.UOffsetT
      err := processAST(&nn, builder, n.Left);
      if err != nil {
        return err
      }

      err = processAST(&nn, builder, n.Right);
      if err != nil {
        return err
      }

      andNode := createConditionalNode(builder, wls.BoolOperationBOOL_AND, "", nn)
      *nodes = append(*nodes, andNode)
      return nil
  }

  return errors.New("unexpected node type")
}

func addRule(builder *PolicyBuilder, id string, description string, node Node) error {
  var nodes []flatbuffers.UOffsetT

  // Create tree
  if err := processAST(&nodes, builder.builder, node); err != nil {
    fmt.Printf("Error: %s\n", err)
    return err
  }

  // Create root and action nodes
  nodeRoot := createConditionalNode(builder.builder, wls.BoolOperationBOOL_AND, id, nodes)
  action := schema.ActionCreate(builder.builder, wls.ActionIdINJECT_ALLOW, id, []string{})

  builder.offsets = append(builder.offsets, schema.PolicyCreate(builder.builder, description, nodeRoot, []flatbuffers.UOffsetT{action}))
  return nil
}

