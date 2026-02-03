#include <dd/policies/policies.h>

#include <dd/log.h>

#include "workload_selection_actions.h"

#define INJECTION_DEFAULT PLCS_EVAL_RESULT_TRUE

/**
 * @brief For the policy priorities and evaluation strategy:
 * All policies will be delayed until a definitive decision
 * can be made in higher priorities. An exception to that is when the final decision needs to be
 * made just before the action is actually taken and then the evaluation result of the highest
 * priority that is definitive will be used.
 */

typedef struct policies_state {
  wls_policies_priority current_processing_priority;
  wls_policies_priority injection_decision_priority;
  plcs_evaluation_result injection_allowed;
  // will indicate that a higher priority policy is still not conclusive and we should fallback to
  // default behavior
  bool should_abstain;
  // language-specific injection default (set after language detection)
  plcs_evaluation_result injection_default;
} policies_state;

static policies_state state;

void wls_actions_reset(void) {
  state.current_processing_priority = WLS_HARDCODED_POLICIES;
  // "no decision"
  state.injection_decision_priority = WLS_POLICY_PRIORITY_UNSET;
  // use the language-specific default if set, otherwise use global default
  state.injection_allowed = state.injection_default;
  // see comment in struct
  state.should_abstain = false;
}

void wls_action_set_injection_default(plcs_evaluation_result default_result) {
  DD_LOG_DEBUG(
      "Setting language-specific injection default to: %s",
      plcs_evaluation_result_to_string(default_result)
  );
  state.injection_default = default_result;
}

static inline void wls_set_decision(plcs_evaluation_result result) {
  state.injection_decision_priority = state.current_processing_priority;
  state.injection_allowed = result;
}

void wls_action_set_injection_allow_deny(plcs_evaluation_result result) {
  DD_LOG_DEBUG(
      "current_processing_priority: %u, injection_decision_priority: %u",
      state.current_processing_priority, state.injection_decision_priority
  );
  // Only update if the new decision comes from >= priority than the one that set it.
  if (state.current_processing_priority >= state.injection_decision_priority) {
    wls_set_decision(result);
  }
}

plcs_errors action_allow_deny_injection(
    plcs_evaluation_result res,
    char *values[],
    size_t value_len,
    const char *description,
    int action_id
) {
  (void)values;
  (void)value_len;
  (void)description;

  // TODO(@natitsechanski): update the action signature to use 'plcs_actions' enum instead of int
  // for the action_id
  DD_LOG_DEBUG(
      "res: '%s', action_id: '%s'", plcs_evaluation_result_to_string(res),
      plcs_actions_to_string((plcs_actions)action_id)
  );
  DD_LOG_DEBUG(
      "current_processing_priority: %u, injection_decision_priority: %u",
      state.current_processing_priority, state.injection_decision_priority
  );

  // if the result is abstain we trigger the flag.
  if (res == PLCS_EVAL_RESULT_ABSTAIN) {
    state.should_abstain = true;
  } else {
    state.should_abstain = false;
  }
  // If we match the rules, we apply the action if it's inject / don't inject
  // Anything else we ignore and fallback to default.
  if (res == PLCS_EVAL_RESULT_TRUE) {
    if ((plcs_actions)action_id == PLCS_ACTION_INJECT_DENY) {
      wls_action_set_injection_allow_deny(PLCS_EVAL_RESULT_FALSE);
    } else if ((plcs_actions)action_id == PLCS_ACTION_INJECT_ALLOW) {
      wls_action_set_injection_allow_deny(PLCS_EVAL_RESULT_TRUE);
    }
  }

  return PLCS_ESUCCESS;
}

void wls_action_set_current_policy_priority(wls_policies_priority priority) {
  state.current_processing_priority = priority;
}

bool wls_action_injection_state(bool final) {
  if (!final && state.should_abstain) {
    return true;
  }
  return state.injection_allowed == PLCS_EVAL_RESULT_TRUE;
}

void wls_actions_init(void) {
  // register actions
  plcs_eval_ctx_register_action(*action_allow_deny_injection, PLCS_ACTION_INJECT_DENY);
  plcs_eval_ctx_register_action(*action_allow_deny_injection, PLCS_ACTION_INJECT_ALLOW);

  // set initial default before language detection
  state.injection_default = INJECTION_DEFAULT;

  // reset the global action state
  wls_actions_reset();
}
