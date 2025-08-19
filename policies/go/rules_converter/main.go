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
 outDir := "out/"

 err := os.MkdirAll(outDir, 0755)
 if err != nil {
   fmt.Printf("Error creating directory: %v\n", err)
   return
 }

 err = os.WriteFile(outDir+fileName, buffer, 0644)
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
    addRule(builder, id, rule.Description, ruleAst)
  }

  buffer := schema.PoliciesCreate(builder.builder, builder.offsets)
  writeBufferToFile(buffer, *output_file)
}

func createNode(builder *flatbuffers.Builder, key string, value string) (flatbuffers.UOffsetT, error) {
  if (key == "process.name") {
    evaluator := schema.StrEvaluatorCreate(builder, wls.StringEvaluatorsPROCESS_EXE_PATH, value, wls.CmpTypeSTRCMP_EXACT)
    return schema.EvaluatorNodeCreate(builder, wls.EvaluatorTypeStrEvaluator, "Check process is" + value, evaluator), nil
  }

  return 0, errors.New("unsupported")
}

func createRoot(builder *flatbuffers.Builder, oper wls.BoolOperation, description string, nodes []flatbuffers.UOffsetT) flatbuffers.UOffsetT {
	nodeRoot := schema.CompositeNodeCreate(builder, oper, description, nodes)
	return schema.NodeTypeWrapperCreate(builder, nodeRoot, wls.NodeTypeCompositeNode)
}

func addRule(builder *PolicyBuilder, id string, description string, node Node) {
  var nodes []flatbuffers.UOffsetT

  switch n := node.(type) {
    case *TermNode:
      if policyNode, err := createNode(builder.builder, n.Field, n.Value); err != nil {
        nodes = append(nodes, policyNode)
      }
  }

  // Create root and action nodes
  nodeRoot := createRoot(builder.builder, wls.BoolOperationBOOL_AND, id, nodes)
  action := schema.ActionCreate(builder.builder, wls.ActionIdINJECT_ALLOW, id, []string{})

  builder.offsets = append(builder.offsets, schema.PolicyCreate(builder.builder, description, nodeRoot, []flatbuffers.UOffsetT{action}))
}

