
#include <eval_ctx.h>
#include <error_codes.h>
#include <evaluator.h>
#include <evaluator_types.h>

#include <stdbool.h>

eval_ctx ctx;
bool eval_ctx_initialized = false;

int ctx_register_string_evaluator(string_evaluator_function_ptr func_ptr, StringEvaluators ix) {
  if (!func_ptr) {
    return E_REGISTER_EVAL_PTR;
  }

  if (ix >= STR_EVAL_COUNT) {
    return E_IX_OVERFLOW;
  }

  ctx.string_evaluators[ix] = func_ptr;
  return E_SUCCESS;
}

int ctx_register_numeric_evaluator(numeric_evaluator_function_ptr func_ptr, NumericEvaluators ix) {
  if (!func_ptr) {
    return E_REGISTER_EVAL_PTR;
  }

  if (ix >= NUM_EVAL_COUNT) {
    return E_IX_OVERFLOW;
  }

  ctx.numeric_evaluators[ix] = func_ptr;
  return E_SUCCESS;
}

int ctx_register_unumeric_evaluator(
    unumeric_evaluator_function_ptr func_ptr,
    NumericEvaluators ix
) {
  if (!func_ptr) {
    return E_REGISTER_EVAL_PTR;
  }

  if (ix >= NUM_EVAL_COUNT) {
    return E_IX_OVERFLOW;
  }

  ctx.unumeric_evaluators[ix] = func_ptr;
  return E_SUCCESS;
}

int ctx_set_str_eval_param(StringEvaluators ix, const char *value) {
  if (ix >= STR_EVAL_COUNT) {
    return E_IX_OVERFLOW;
  }

  ctx.string_params[ix] = value;
  return E_SUCCESS;
}

int ctx_set_num_eval_param(NumericEvaluators ix, const long value) {
  if (ix >= NUM_EVAL_COUNT) {
    return E_IX_OVERFLOW;
  }

  ctx.numeric_params[ix] = value;
  return E_SUCCESS;
}

int ctx_set_unum_eval_param(NumericEvaluators ix, const unsigned long value) {
  if (ix >= NUM_EVAL_COUNT) {
    return E_IX_OVERFLOW;
  }

  ctx.unumeric_params[ix] = value;
  return E_SUCCESS;
}

int ctx_register_action(action_function_ptr action, Actions ix) {
  if (ix >= ACTIONS_COUNT) {
    return E_IX_OVERFLOW;
  }

  ctx.actions[ix] = action;
  return E_SUCCESS;
}

/**
 * @brief This function sets all evaluator function pointers to NULL and parameters to their 'not set' values
 * @return error code E_SUCCESS(0) on success, or a negative error code on failure
 */
int eval_ctx_init(void) {
  if (eval_ctx_initialized) {
   return -E_INITIZLIED;
  }
  // Initialize all evaluators to NULL
  for (int i = 0; i < STR_EVAL_COUNT; ++i) {
    ctx.string_evaluators[i] = NULL;
    ctx.string_params[i] = STR_NOT_SET;
  }

  for (int i = 0; i < NUM_EVAL_COUNT; ++i) {
    ctx.numeric_evaluators[i] = NULL;
    ctx.numeric_params[i] = NUM_NOT_SET;
    ctx.unumeric_evaluators[i] = NULL;
    ctx.unumeric_params[i] = UNUM_NOT_SET;
  }

  for (int i = 0; i < ACTIONS_COUNT; ++i) {
    ctx.actions[i] = NULL;
  }
  eval_ctx_initialized = true;
  return E_SUCCESS;
}

eval_ctx *get_eval_ctx(void) {
  if (!eval_ctx_initialized) {
    int res = eval_ctx_init();
    if (res != E_SUCCESS) {
      return NULL; // or handle error
    }
    eval_ctx_initialized = true;
  }
  return &ctx;
}