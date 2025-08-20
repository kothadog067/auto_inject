#include <dd/log.h>
#include <dd/policies/policies.h>
#include <dd/workload_selection.h>

#include "policies_buffers.h"
#include "workload_selection.h"
#include "workload_selection_hardcoded.h"

#include <string.h>

#define COMPONENT_NAME "injector"

#ifndef REMOTE_POLICY_FILE
#define REMOTE_POLICY_FILE                                                                         \
  "/etc/datadog-agent/managed/datadog-agent/experiment/apm_workload_selection.bin"
#endif

#ifndef USER_POLICY_FILE
#define USER_POLICY_FILE "/etc/datadog-agent/user_policy.bin"
#endif

typedef struct policies_state {
  plcs_evaluation_result injection_allowed;
} policies_state;

policies_state state = {
    .injection_allowed =
        EVAL_RESULT_TRUE,  // for the linux injector we DEFAULT TO ALLOWING injection!
};

policy_buffer hardcoded_policy = {
    .filename = NULL,
    .data = NULL,
    .size = 0,
    .type = POLICY_HARDCODED,
    .optional = true,
    .munmap = false,       // hardcoded policies are compiled into the binary
    .error = DD_ESUCCESS,  // no error by default
};

policy_buffer remote_policy = {
    .filename = REMOTE_POLICY_FILE,
    .data = NULL,
    .size = 0,
    .type = POLICY_REMOTE,
    .optional = true,
    .munmap = true,
    .error = DD_ESUCCESS,  // no error by default
};

policy_buffer user_policy = {
    .filename = USER_POLICY_FILE,
    .data = NULL,
    .size = 0,
    .type = POLICY_USER,
    .optional = true,
    .munmap = true,
    .error = DD_ESUCCESS,  // no error by default
};

policy_buffer *policies_buffers[] = {
    &hardcoded_policy,            /* lowest priority */
    &user_policy, &remote_policy, /* highest priority */
};

static inline size_t policies_buffers_count(void) {
  return sizeof(policies_buffers) / sizeof(policies_buffers[0]);
}

int update_str_param(plcs_string_evaluators eval_id, const char *param) {
  return plcs_eval_ctx_set_str_eval_param(eval_id, param);
  // TODO: add a map of all used evaluators and trigger a reevaluation if needed
}

int update_num_param(plcs_numeric_evaluators eval_id, const long param) {
  return plcs_eval_ctx_set_num_eval_param(eval_id, param);
  // TODO: add a map of all used evaluators and trigger a reevaluation if needed
}

plcs_evaluation_result allow_injection(void) {
  // for now we trigger a reevaluation of the policies every time we check
  for (size_t i = 0; i < policies_buffers_count(); i++) {
    policy_buffer *policy = policies_buffers[i];
    if (policy && (policy->data == NULL || policy->size == 0)) {
      if (policy->optional) {
        continue;  // skip optional policies
      }
      DD_LOG_ERROR("policy %s is not loaded", policy->filename);
      return EVAL_RESULT_FALSE;  // if a mandatory policy is not loaded, we cannot allow injection
    }
    plcs_evaluate_buffer(policy->data, policy->size);
  }

  return state.injection_allowed;
}

void init_policies_buffers() {
  void load_hardcoded_policy();
  void load_user_remote_policy();
  void load_user_local_policy();

  // read hardcoded
  // read remote
  // read user provided policies
  // Initialize hardcoded policy buffer
  hardcoded_policy.data = hardcoded_policies_buffer;
  hardcoded_policy.size = sizeof(hardcoded_policies_buffer);

  // initialize remote and user policies
  mmap_policies(policies_buffers, policies_buffers_count());
}

plcs_errors action_allow_deny_injection(
    plcs_evaluation_result res,
    char *values[],
    size_t value_len,
    const char *description,
    int action_id
) {
  (void)res;
  (void)values;
  (void)value_len;
  (void)description;

  // If we match the rules, we apply the action if it's inject / don't inject
  // Anything else we ignore and fallback to default.
  if (res == EVAL_RESULT_TRUE) {
    if (action_id == INJECT_DENY) {
      state.injection_allowed = EVAL_RESULT_FALSE;
    } else if (action_id == INJECT_ALLOW) {
      state.injection_allowed = EVAL_RESULT_TRUE;
    }
  }

  return DD_ESUCCESS;
}

bool wls_init(void) {
  // set component type
  wls_set_component(COMPONENT_NAME);

  init_policies_buffers();

  // register actions
  plcs_eval_ctx_register_action(*action_allow_deny_injection, INJECT_DENY);
  plcs_eval_ctx_register_action(*action_allow_deny_injection, INJECT_ALLOW);
  return true;
}

bool policies_teardown(void) {
  unmap_policies(policies_buffers, policies_buffers_count());
  return true;
}
