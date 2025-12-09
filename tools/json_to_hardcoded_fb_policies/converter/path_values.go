package converter

import (
	"errors"

	"github.com/DataDog/dd-policy-engine/go/schema"
	"github.com/DataDog/dd-policy-engine/go/schema/dd/wls"

	flatbuffers "github.com/google/flatbuffers/go"
)

type CompareStrategy int

type JSONPathValue struct {
	Cmp_strategy string `json:"cmp_strategy"`
	Value        string `json:"value"`
	Value_type   string `json:"value_type"` // Value_type should be converted to wls.StringEvaluators
	Description  string `json:"description,omitempty"`
}

func strOrEmpty(s *string) string {
	if s != nil {
		return *s
	}
	return ""
}

func JsonStrValueTypeToWls(value_type string) (wls.StringEvaluators, error) {
	switch value_type {
	case "process_exe":
		return wls.StringEvaluatorsPROCESS_EXE, nil
	case "exe_full_path":
		return wls.StringEvaluatorsPROCESS_EXE_FULL_PATH, nil
	case "class":
		return wls.StringEvaluatorsRUNTIME_ENTRY_POINT_CLASS, nil // Example, adjust as needed
	case "entry_file":
		return wls.StringEvaluatorsRUNTIME_ENTRY_POINT_FILE, nil // Example, adjust as needed
	default:
		return wls.StringEvaluatorsSTRING_EVAL_UNKNOWN, errors.New("invalid\\unsupported string evaluator!") // Default case, can be adjusted as needed
	}
}

func JsonStrCompareStrategyToWls(cmp_strategy string) (wls.CmpTypeSTR, error) {
	switch cmp_strategy {
	case "prefix":
		return wls.CmpTypeSTRCMP_PREFIX, nil
	case "suffix":
		return wls.CmpTypeSTRCMP_SUFFIX, nil
	case "contains":
		return wls.CmpTypeSTRCMP_CONTAINS, nil
	case "equals":
		return wls.CmpTypeSTRCMP_EXACT, nil
	default:
		return wls.CmpTypeSTRCMP_STR_UNKNOWN, errors.New("invalid\\unsupported string compare strategy!") // Default case, can be adjusted as needed
	}
}

func (v JSONPathValue) ConvertToWLS(builder *flatbuffers.Builder) (flatbuffers.UOffsetT, error) {

	str_evaluator, err := JsonStrValueTypeToWls(v.Value_type)
	if err != nil {
		return 0, err
	}

	cmp_strategy, err := JsonStrCompareStrategyToWls(v.Cmp_strategy)
	if err != nil {
		return 0, err
	}

	fb_str_evaluator := schema.StrEvaluatorCreate(builder, str_evaluator, v.Value, cmp_strategy)

	str_evaluator_node := schema.EvaluatorNodeCreate(builder, wls.EvaluatorTypeStrEvaluator, strOrEmpty(&v.Description), fb_str_evaluator)

	return schema.NodeTypeWrapperCreate(builder, str_evaluator_node, wls.NodeTypeEvaluatorNode), nil

}
