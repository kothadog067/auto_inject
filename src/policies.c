#include <stdbool.h>

#include <ctx.h>
#include <dd/policies.h>
#include <evaluator_types.h>

char registered_str_evaluators[STR_EVAL_COUNT];
char registered_num_evaluators[NUM_EVAL_COUNT];

typedef struct policies_state {
  BooleanResult allow_injection;
} policies_state;

policies_state state = {
    .allow_injection = RESULT_X,  // default to dont-care
};

int update_str_param(StringEvaluators eval_id, const char *param) {
  int res = ctx_set_str_eval_param(eval_id, param);

  if (registered_str_evaluators[eval_id]) {
    // reevaluate rules
  }

  return res;
}

int update_num_param(NumericEvaluators eval_id, const long param) {
  int res = ctx_set_num_eval_param(eval_id, param);

  if (registered_num_evaluators[eval_id]) {
    // reevaluate rules
  }

  return res;
}

int set_process_path(const char *path) {
  return update_str_param(PROCESS_EXE_PATH, path);
}

int set_process_runtime(const char *runtime) {
  return update_str_param(RUNTIME_LANGUAGE, runtime);
}

int set_process_runtime_version(const char *runtime_ver) {
  return update_str_param(RUNTIME_VERSION, runtime_ver);
}

int set_hostname(const char *hostname) {
  return update_str_param(HOST_NAME, hostname);
}

BooleanResult allow_injection(void) {
  return state.allow_injection;
}

// implement actions

// implement evaluators

bool policies_init(void) {
  // register actions
  // register evaluators

  return true;
}
