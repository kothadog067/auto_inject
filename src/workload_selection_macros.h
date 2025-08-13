#pragma once

#include <dd/configuration.h>
#include <dd/workload_selection.h>

#define STR_EVALUATOR_SIGNATURE(name) int wls_set_##name(const char *name)
#define NUM_EVALUATOR_SIGNATURE(name) int wls_set_##name(long name)
#define UNUM_EVALUATOR_SIGNATURE(name) int wls_set_##name(unsigned long name)

#define SETTER_BODY(name, evaluator_id, evaluator_function, type)                                  \
  if (config_is_debug()) {                                                                         \
    plcs_eval_ctx_register_##type##_evaluator(evaluator_function, evaluator_id);                   \
  }                                                                                                \
  return update_##type##_param(evaluator_id, name);

#define ADD_STR_EVALUATOR_PARAM_SETTER(name, evaluator_id, evaluator_function)                     \
  STR_EVALUATOR_SIGNATURE(name) {                                                                  \
    SETTER_BODY(name, evaluator_id, evaluator_function, str)                                       \
  }

#define ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(name, evaluator_id)                                   \
  ADD_STR_EVALUATOR_PARAM_SETTER(name, evaluator_id, debug_string_evaluator)
