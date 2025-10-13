#include <stdbool.h>

#include <dd/configuration.h>
#include <dd/policies/policies.h>

#include "policies_debug_eval.h"

// auto generated
#include "policies/hardcoded.h"

char registered_str_evaluators[PLCS_STR_EVAL__COUNT];
char registered_num_evaluators[PLCS_NUM_EVAL__COUNT];

typedef struct policies {
  void *buffer;  // buffer to hold the policies data
  size_t buffer_size;
  plcs_evaluation_result injection_allowed;
} policies_state;

policies_state state = {
    .buffer = NULL,
    .injection_allowed = PLCS_EVAL_RESULT_ABSTAIN,  // default to dont-care
};

int update_str_param(plcs_string_evaluators eval_id, const char *param) {
  return plcs_eval_ctx_set_str_eval_param(eval_id, param);
  // TODO: add a map of all used evaluators and trigger a reevaluation if needed
}

int update_num_param(plcs_numeric_evaluators eval_id, const long param) {
  return plcs_eval_ctx_set_num_eval_param(eval_id, param);
  // TODO: add a map of all used evaluators and trigger a reevaluation if needed
}

int set_process_path(const char *path) {
  if (config_is_debug()) {
    plcs_eval_ctx_register_str_evaluator(
        debug_string_evaluator, PLCS_STR_EVAL_PROCESS_EXE_FULL_PATH
    );
  }
  return update_str_param(PLCS_STR_EVAL_PROCESS_EXE_FULL_PATH, path);
}

int set_process_basedir(const char *basedir) {
  if (config_is_debug()) {
    plcs_eval_ctx_register_str_evaluator(
        debug_string_evaluator, PLCS_STR_EVAL_PROCESS_BASEDIR_PATH
    );
  }
  return update_str_param(PLCS_STR_EVAL_PROCESS_BASEDIR_PATH, basedir);
}

int set_process_runtime(const char *runtime) {
  if (config_is_debug()) {
    plcs_eval_ctx_register_str_evaluator(debug_string_evaluator, PLCS_STR_EVAL_RUNTIME_LANGUAGE);
  }
  return update_str_param(PLCS_STR_EVAL_RUNTIME_LANGUAGE, runtime);
}

int set_process_runtime_version(const char *runtime_ver) {
  if (config_is_debug()) {
    plcs_eval_ctx_register_str_evaluator(debug_string_evaluator, PLCS_STR_EVAL_RUNTIME_VERSION);
  }
  return update_str_param(PLCS_STR_EVAL_RUNTIME_VERSION, runtime_ver);
}

int set_hostname(const char *hostname) {
  if (config_is_debug()) {
    plcs_eval_ctx_register_str_evaluator(debug_string_evaluator, PLCS_STR_EVAL_HOST_NAME);
  }
  return update_str_param(PLCS_STR_EVAL_HOST_NAME, hostname);
}

plcs_evaluation_result allow_injection(void) {
  // for now we trigger a reevaluation of the policies every time we check
  plcs_evaluate_buffer(state.buffer, state.buffer_size);
  return state.injection_allowed;
}

bool policies_init(void) {
  // register actions

  return true;
}
