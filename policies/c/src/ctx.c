
#include <ctx.h>
#include <error_codes.h>
#include <evaluator.h>
#include <evaluator_types.h>

ctx_model ctx;

int ctx_register_string_evaluator(string_evaluator_function_ptr func_ptr, StringEvaluators ix) {
  if (!func_ptr) {
    return -E_REGISTER_EVAL_PTR;
  }

  if (ix >= STR_EVAL_COUNT) {
    return -E_IX_OVERFLOW;
  }

  ctx.string_evaluators[ix] = func_ptr;
  return E_SUCCESS;
}

int ctx_register_numeric_evaluator(numeric_evaluator_function_ptr func_ptr, NumericEvaluators ix) {
  if (!func_ptr) {
    return -E_REGISTER_EVAL_PTR;
  }

  if (ix >= NUM_EVAL_COUNT) {
    return -E_IX_OVERFLOW;
  }

  ctx.numeric_evaluators[ix] = func_ptr;
  return E_SUCCESS;
}

int ctx_register_unumeric_evaluator(
    unumeric_evaluator_function_ptr func_ptr,
    NumericEvaluators ix
) {
  if (!func_ptr) {
    return -E_REGISTER_EVAL_PTR;
  }

  if (ix >= NUM_EVAL_COUNT) {
    return -E_IX_OVERFLOW;
  }

  ctx.unumeric_evaluators[ix] = func_ptr;
  return E_SUCCESS;
}

int ctx_set_str_eval_param(StringEvaluators ix, const char *value) {
  if (ix >= STR_EVAL_COUNT) {
    return -E_IX_OVERFLOW;
  }

  ctx.string_params[ix] = value;
  return E_SUCCESS;
}

int ctx_set_num_eval_param(NumericEvaluators ix, const long value) {
  if (ix >= NUM_EVAL_COUNT) {
    return -E_IX_OVERFLOW;
  }

  ctx.numeric_params[ix] = value;
  return E_SUCCESS;
}

int ctx_set_unum_eval_param(NumericEvaluators ix, const unsigned long value) {
  if (ix >= NUM_EVAL_COUNT) {
    return -E_IX_OVERFLOW;
  }

  ctx.unumeric_params[ix] = value;
  return E_SUCCESS;
}

int ctx_register_action(action_function_ptr action, Actions ix) {
  if (ix >= ACTIONS_COUNT) {
    return -E_IX_OVERFLOW;
  }

  ctx.actions[ix] = action;
  return E_SUCCESS;
}

ctx_model *get_ctx(void) {
  return &ctx;
}
