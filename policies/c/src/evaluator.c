#include <boolean_operation.h>
#include <boolean_result.h>
#include <error_codes.h>
#include <evaluator.h>
#include <evaluator_default.h>

// not a fan of this, but given the recursive nature of this function...
BooleanResult evaluate_rules(ns(NodeTypeWrapper_table_t) node, ctx_model *ctx);

BooleanResult node_evaluator(ns(NodeLeaf_table_t) node, ctx_model *ctx) {
  BooleanResult result = RESULT_X;
  ns(EvaluatorType_union_t) evaluator = ns(NodeLeaf_eval_union)(node);
  int eval_ix;
  switch (evaluator.type) {
    case ns(EvaluatorType_StrEvaluator):
      ns(StrEvaluator_table_t) str_eval = evaluator.value;
      eval_ix = ns(StrEvaluator_id)(str_eval);
      if (eval_ix < STR_EVAL_COUNT && ctx->string_params[eval_ix] != STR_NOT_SET) {
        string_evaluator_function_ptr eval = ctx->string_evaluators[eval_ix] ? ctx->string_evaluators[eval_ix] : default_string_evaluator;
        return eval(str_eval, ctx->string_params[eval_ix]);
      }
      break;

    case ns(EvaluatorType_NumEvaluator):
      ns(NumEvaluator_table_t) num_eval = evaluator.value;
      eval_ix = ns(NumEvaluator_id)(num_eval);
      if (eval_ix < NUM_EVAL_COUNT && ctx->numeric_params[eval_ix] != NUM_NOT_SET) {
        numeric_evaluator_function_ptr eval = ctx->numeric_evaluators[eval_ix] ? ctx->numeric_evaluators[eval_ix] : default_numeric_evaluator;
        return eval(num_eval, ctx->numeric_params[eval_ix]);
      }
      break;

    case ns(EvaluatorType_UNumEvaluator):
      ns(UNumEvaluator_table_t) unum_eval = evaluator.value;
      eval_ix = ns(UNumEvaluator_id)(unum_eval);
      if (eval_ix < NUM_EVAL_COUNT && ctx->unumeric_evaluators[eval_ix]) {
        return ctx->unumeric_evaluators[eval_ix](
            unum_eval, ctx->unumeric_params[eval_ix] ? ctx->unumeric_params[eval_ix] : 0
        );
      }
      if (eval_ix < NUM_EVAL_COUNT && ctx->unumeric_params[eval_ix] != UNUM_NOT_SET) {
        unumeric_evaluator_function_ptr eval = ctx->unumeric_evaluators[eval_ix] ? ctx->unumeric_evaluators[eval_ix] : default_unumeric_evaluator;
        return eval(unum_eval, ctx->unumeric_params[eval_ix]);
      }
      break;

    default:
      // report error unknown evaluator type
      return result;
      break;
  }

  return RESULT_X;
}

static inline BooleanResult DoAnd(BooleanResult a, BooleanResult b) {
  // 0 & {0, 1, x} -> 0
  if (a == RESULT_FALSE || b == RESULT_FALSE) {
    return RESULT_FALSE;
  }

  // {1} & {1} -> a & b
  if (a != RESULT_X && b != RESULT_X) {
    return RESULT_TRUE;
  }

  // {1, x} & {x} -> x
  return RESULT_X;
}

static inline BooleanResult DoOr(BooleanResult a, BooleanResult b) {
  // {1} | {0, 1, x} -> 1
  if (a == RESULT_TRUE || b == RESULT_TRUE) {
    return RESULT_TRUE;
  }

  // {0, 1} | {0, 1} -> a | b
  if (a != RESULT_X && b != RESULT_X) {
    return RESULT_FALSE;
  }

  // {0, x} | {x} -> x
  return RESULT_X;
}

static inline BooleanResult DoNot(BooleanResult res) {
  return res == RESULT_X ? RESULT_X : !res;
}

BooleanResult DoOper(BooleanOperation oper, BooleanResult a, BooleanResult b) {
  switch (oper) {
    case BOOL_AND:
      return DoAnd(a, b);
      break;

    case BOOL_OR:
      return DoOr(a, b);
      break;

    case BOOL_NOT:
      return DoNot(a);
      break;

    default:
      // error unknown result
      return RESULT_X;
      break;
  }
}

BooleanResult root_evaluator(ns(NodeRoot_table_t) node, ctx_model *ctx) {
  if (!node || !ctx) {
    return RESULT_X;
  }

  BooleanResult res;

  ns(NodeTypeWrapper_vec_t) children = ns(NodeRoot_children)(node);
  size_t children_len = ns(NodeTypeWrapper_vec_len)(children);
  BooleanOperation oper = ns(NodeRoot_op)(node);
  switch (oper) {
    case BOOL_OR:
      res = RESULT_FALSE;
      break;

    case BOOL_AND:
      res = RESULT_TRUE;
      break;

    case BOOL_NOT:
      // CAN ONLY HAVE ONE CHILD!
      // otherwise this is a non valid boolean operation
      if (children_len != 1) {
        // log error
        return RESULT_X;
      }
      return DoNot(evaluate_rules(ns(NodeTypeWrapper_vec_at)(children, 0), ctx));
      break;
  }

  // keep iterating recursively over the tree
  for (size_t ix = 0; ix < children_len; ++ix) {
    res = DoOper(oper, res, evaluate_rules(ns(NodeTypeWrapper_vec_at)(children, ix), ctx));
  }

  return res;
}

BooleanResult evaluate_rules(ns(NodeTypeWrapper_table_t) node, ctx_model *ctx) {
  switch (ns(NodeTypeWrapper_node_type)(node)) {
    case ns(NodeType_NodeLeaf):
      ns(NodeLeaf_table_t) leaf = ns(NodeTypeWrapper_node)(node);
      return node_evaluator(leaf, ctx);
      break;

    case ns(NodeType_NodeRoot):
      ns(NodeRoot_table_t) root = ns(NodeTypeWrapper_node)(node);
      return root_evaluator(root, ctx);
      break;

    default:
      // error, unknown node type!
      break;
  }

  // log error
  return RESULT_X;
}

static inline int
perform_actions(BooleanResult eval_res, ns(Action_vec_t) actions_vec, ctx_model *ctx) {
  // iterate
  size_t len = ns(Action_vec_len)(actions_vec);
  int res = 0;
  for (size_t ix = 0; ix < len; ++ix) {
    ns(Action_table_t) action = ns(Action_vec_at)(actions_vec, ix);
    int action_id = ns(Action_action)(action);
    if (action_id < ACTIONS_COUNT && ctx->actions[action_id]) {
      res -= ctx->actions[action_id](eval_res, ns(Action_values)(action));
    }
  }

  return res;
}

int evaluate_policy(ns(Policy_table_t) policy, ctx_model *ctx) {
  // extract actions
  ns(Action_vec_t) actions = dd_wls_Policy_actions(policy);
  // extract rules
  ns(NodeTypeWrapper_table_t) rules = ns(Policy_rules)(policy);
  if (!actions || !rules) {
    // log error
    return -E_NULL_PTR;
  }
  // evaluate rules
  BooleanResult eval_res = evaluate_rules(rules, ctx);

  // perform actions given evaluation result
  return perform_actions(eval_res, actions, ctx);
}

int evaluate_buffer(uint8_t *buffer, ctx_model *ctx) {
  ns(Policy_vec_t) policies = get_policies(buffer);
  if (!policies) {
    // log error
    return -E_NULL_PTR;
  }

  size_t policies_count = ns(Policy_vec_len)(policies);
  if (policies_count == 0) {
    // log error
    return -E_NULL_PTR;
  }

  int total_errors = 0;
  for (size_t ix = 0; ix < policies_count; ++ix) {
    ns(Policy_table_t) policy = ns(Policy_vec_at)(policies, ix);
    if (!policy) {
      // log error
      return -E_NULL_PTR;
    }
    int res = evaluate_policy(policy, ctx);
    // success is 0, errors are < 0, if total_errors is < 0, it means there was an error
    // TODO: track these errors
    total_errors += res;
  }

  return total_errors;
}
