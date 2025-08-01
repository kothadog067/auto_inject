#include <stdbool.h>

#include <dd/configuration.h>
#include <dd/policies.h>
#include <evaluator.h>
#include <evaluator_types.h>

#include "policies_debug_eval.h"

char registered_str_evaluators[STR_EVAL_COUNT];
char registered_num_evaluators[NUM_EVAL_COUNT];

typedef struct policies {
  void *buffer;  // buffer to hold the policies data
  EvaluationResult injection_allowed;
} policies_state;

policies_state state = {
    .buffer = NULL,
    .injection_allowed = RESULT_ABSTAIN,  // default to dont-care
};

int update_str_param(StringEvaluators eval_id, const char *param) {
  return eval_ctx_set_str_eval_param(eval_id, param);
  // TODO: add a map of all used evaluators and trigger a reevaluation if needed
}

int update_num_param(NumericEvaluators eval_id, const long param) {
  return eval_ctx_set_num_eval_param(eval_id, param);
  // TODO: add a map of all used evaluators and trigger a reevaluation if needed
}

int set_process_path(const char *path) {
  if (config_is_debug()) {
    eval_ctx_register_string_evaluator(debug_string_evaluator, PROCESS_EXE_PATH);
  }
  return update_str_param(PROCESS_EXE_PATH, path);
}

int set_process_basedir(const char *basedir) {
  if (config_is_debug()) {
    eval_ctx_register_string_evaluator(debug_string_evaluator, PROCESS_BASEDIR_PATH);
  }
  return update_str_param(PROCESS_BASEDIR_PATH, basedir);
}

int set_process_runtime(const char *runtime) {
  if (config_is_debug()) {
    eval_ctx_register_string_evaluator(debug_string_evaluator, RUNTIME_LANGUAGE);
  }
  return update_str_param(RUNTIME_LANGUAGE, runtime);
}

int set_process_runtime_version(const char *runtime_ver) {
  if (config_is_debug()) {
    eval_ctx_register_string_evaluator(debug_string_evaluator, RUNTIME_VERSION);
  }
  return update_str_param(RUNTIME_VERSION, runtime_ver);
}

int set_hostname(const char *hostname) {
  if (config_is_debug()) {
    eval_ctx_register_string_evaluator(debug_string_evaluator, HOST_NAME);
  }
  return update_str_param(HOST_NAME, hostname);
}

EvaluationResult allow_injection(void) {
  // for now we trigger a reevaluation of the policies every time we check
  evaluate_buffer(state.buffer);
  return state.injection_allowed;
}

bool policies_init(void) {
  // register actions

  return true;
}
