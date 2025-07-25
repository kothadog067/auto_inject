
#include <error_codes.h>
#include <eval_ctx.h>
#include <evaluator.h>

#include "eval_ctx.h"

#include <stdbool.h>

static eval_ctx ctx;
bool eval_ctx_initialized = false;

policies_errors eval_ctx_register_string_evaluator(string_evaluator_function_ptr func_ptr, StringEvaluators ix) {
  if (!func_ptr) {
    return DD_EREGISTER_EVAL_PTR;
  }

  if (ix >= STR_EVAL_COUNT) {
    return DD_EIX_OVERFLOW;
  }

  ctx.string_evaluators[ix].function_ptr = func_ptr;
  return DD_ESUCCESS;
}

policies_errors eval_ctx_register_numeric_evaluator(numeric_evaluator_function_ptr func_ptr, NumericEvaluators ix) {
  if (!func_ptr) {
    return DD_EREGISTER_EVAL_PTR;
  }

  if (ix >= NUM_EVAL_COUNT) {
    return DD_EIX_OVERFLOW;
  }

  ctx.numeric_evaluators[ix].function_ptr = func_ptr;
  return DD_ESUCCESS;
}

policies_errors eval_ctx_register_unumeric_evaluator(unumeric_evaluator_function_ptr func_ptr, NumericEvaluators ix) {
  if (!func_ptr) {
    return DD_EREGISTER_EVAL_PTR;
  }

  if (ix >= NUM_EVAL_COUNT) {
    return DD_EIX_OVERFLOW;
  }

  ctx.unumeric_evaluators[ix].function_ptr = func_ptr;
  return DD_ESUCCESS;
}

policies_errors eval_ctx_set_str_eval_param(StringEvaluators ix, const char *value) {
  if (ix >= STR_EVAL_COUNT) {
    return DD_EIX_OVERFLOW;
  }

  ctx.string_evaluators[ix].value = value;
  return DD_ESUCCESS;
}

policies_errors eval_ctx_set_num_eval_param(NumericEvaluators ix, const long value) {
  if (ix >= NUM_EVAL_COUNT) {
    return DD_EIX_OVERFLOW;
  }

  ctx.numeric_evaluators[ix].value = value;
  return DD_ESUCCESS;
}

policies_errors eval_ctx_set_unum_eval_param(NumericEvaluators ix, const unsigned long value) {
  if (ix >= NUM_EVAL_COUNT) {
    return DD_EIX_OVERFLOW;
  }

  ctx.unumeric_evaluators[ix].value = value;
  return DD_ESUCCESS;
}

policies_errors eval_ctx_register_action(action_function_ptr action, Actions ix) {
  if (ix >= ACTIONS_COUNT) {
    return DD_EIX_OVERFLOW;
  }

  ctx.actions[ix].function_ptr = action;
  return DD_ESUCCESS;
}

action_function_ptr eval_ctx_get_action(Actions ix) {
  if (ix >= ACTIONS_COUNT) {
    ctx.error = DD_EIX_OVERFLOW;
    return NULL;
  }

  return ctx.actions[ix].function_ptr;
}

string_evaluator_function_ptr eval_ctx_get_string_evaluator(StringEvaluators id) {
  if (id >= STR_EVAL_COUNT) {
    ctx.error = DD_EIX_OVERFLOW;
    return NULL;
  }

  return ctx.string_evaluators[id].function_ptr;
}

const char *eval_ctx_get_string_param(StringEvaluators id) {
  if (id >= STR_EVAL_COUNT) {
    ctx.error = DD_EIX_OVERFLOW;
    return STR_NOT_SET;
  }

  return ctx.string_evaluators[id].value;
}

numeric_evaluator_function_ptr eval_ctx_get_numeric_evaluator(NumericEvaluators id) {
  if (id >= NUM_EVAL_COUNT) {
    ctx.error = DD_EIX_OVERFLOW;
    return NULL;
  }

  return ctx.numeric_evaluators[id].function_ptr;
}

long eval_ctx_get_numeric_param(NumericEvaluators id) {
  if (id >= NUM_EVAL_COUNT) {
    ctx.error = DD_EIX_OVERFLOW;
    return NUM_NOT_SET;
  }

  return ctx.numeric_evaluators[id].value;
}

unumeric_evaluator_function_ptr eval_ctx_get_unumeric_evaluator(NumericEvaluators id) {
  if (id >= NUM_EVAL_COUNT) {
    ctx.error = DD_EIX_OVERFLOW;
    return NULL;
  }

  return ctx.unumeric_evaluators[id].function_ptr;
}

unsigned long eval_ctx_get_unumeric_param(NumericEvaluators id) {
  if (id >= NUM_EVAL_COUNT) {
    ctx.error = DD_EIX_OVERFLOW;
    return UNUM_NOT_SET;
  }

  return ctx.unumeric_evaluators[id].value;
}

// TODO: consider implementing it as a stack to preserve error history
void eval_ctx_set_error(policies_errors error) {
  ctx.error = error;
}

// TODO: consider implementing it as a stack to preserve error history
void eval_ctx_set_action_error(Actions ix, policies_errors error) {
  if (ix < ACTIONS_COUNT) {

    ctx.actions[ix].error = error;
  }
}


void eval_ctx_set_str_eval_error(StringEvaluators ix, policies_errors error) {
  if (ix < STR_EVAL_COUNT) {

    ctx.string_evaluators[ix].error = error;
  }
}

void eval_ctx_set_num_eval_error(NumericEvaluators ix, policies_errors error) {
  if (ix < NUM_EVAL_COUNT) {

    ctx.numeric_evaluators[ix].error = error;
  }
}

void eval_ctx_set_unum_eval_error(NumericEvaluators ix, policies_errors error) {
  if (ix < NUM_EVAL_COUNT) {

    ctx.unumeric_evaluators[ix].error = error;
  }
}

policies_errors eval_ctx_peek_last_error(void) {
  return ctx.error;
}

policies_errors eval_ctx_get_last_error(void) {
  policies_errors error = ctx.error;
  // reset
  ctx.error = DD_ESUCCESS;
  return error;
}

void eval_ctx_reset(void) {
  // Reset all evaluators to NULL and parameters to their 'not set' values
  for (int i = 0; i < STR_EVAL_COUNT; ++i) {
    ctx.string_evaluators[i].error = DD_ESUCCESS;
  }

  for (int i = 0; i < NUM_EVAL_COUNT; ++i) {
    ctx.numeric_evaluators[i].error = DD_ESUCCESS;
    ctx.unumeric_evaluators[i].error = DD_ESUCCESS;
  }

  for (int i = 0; i < ACTIONS_COUNT; ++i) {
    ctx.actions[i].error = DD_ESUCCESS;
  }

  ctx.error = DD_ESUCCESS;
}

int eval_ctx_init(void) {
  if (eval_ctx_initialized) {
    return -DD_EINITIZLIED;
  }

  // Initialize all evaluators to NULL
  for (int i = 0; i < STR_EVAL_COUNT; ++i) {
    ctx.string_evaluators[i].error = DD_ESUCCESS;
    ctx.string_evaluators[i].function_ptr = NULL;
    ctx.string_evaluators[i].value = STR_NOT_SET;
  }

  for (int i = 0; i < NUM_EVAL_COUNT; ++i) {
    ctx.numeric_evaluators[i].error = DD_ESUCCESS;
    ctx.numeric_evaluators[i].function_ptr = NULL;
    ctx.numeric_evaluators[i].value = NUM_NOT_SET;

    ctx.unumeric_evaluators[i].error = DD_ESUCCESS;
    ctx.unumeric_evaluators[i].function_ptr = NULL;
    ctx.unumeric_evaluators[i].value = NUM_NOT_SET;
  }

  for (int i = 0; i < ACTIONS_COUNT; ++i) {
    ctx.actions[i].function_ptr = NULL;
    ctx.actions[i].error = DD_ESUCCESS;
  }

  ctx.error = DD_ESUCCESS;

  eval_ctx_initialized = true;
  return DD_ESUCCESS;
}

eval_ctx *get_eval_ctx(void) {
  if (!eval_ctx_initialized) {
    int res = eval_ctx_init();
    if (res != DD_ESUCCESS) {
      return NULL;  // or handle error
    }
    eval_ctx_initialized = true;
  }
  return &ctx;
}
