#include <dd/policies/policies.h>

#include <dd/log.h>

#include "workload_selection_actions.h"

#define INJECTION_DEFAULT PLCS_EVAL_RESULT_TRUE

/**
 * @brief For the policy priorities and evaluation strategy:
 * All policies except for WLS_RC_BREAK_GLASS evaluation will be delayed until a definitive decision
 * can be made in higher priorities. An exception to that is when the final decision needs to be
 * made just before the action is actually taken and then the evaluation result of the highest
 * priority that is definitive will be used. With WLS_RC_BREAK_GLASS, every policy evaluated there
 * will be definitive and non definitive evaluations (ABSTAIN result) will not prevent from
 * publishing the result - this can be used for cases for example where we don't want to inject to a
 * specific Distro because we found a bug or a specific runtime version, etc.
 */

typedef struct policies_state {
  wls_policies_priority current_processing_priority;
  wls_policies_priority injection_decision_priority;
  plcs_evaluation_result injection_allowed;
  // will indicate that a higher priority policy is still not conclusive and we should fallback to
  // default behavior
  bool should_abstain;
} policies_state;

static policies_state state;

void wls_actions_reset(void) {
  state.current_processing_priority = WLS_HARDCODED_POLICIES;
  // "no decision"
  state.injection_decision_priority = WLS_POLICY_PRIORITY_UNSET;
  // default = allow
  state.injection_allowed = INJECTION_DEFAULT;
  // see comment in struct
  state.should_abstain = false;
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

  DD_LOG_DEBUG(
      "res: '%s', action_id: '%s'", plcs_evaluation_result_to_string(res),
      plcs_actions_to_string(action_id)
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
    if (action_id == PLCS_ACTION_INJECT_DENY) {
      wls_action_set_injection_allow_deny(PLCS_EVAL_RESULT_FALSE);
    } else if (action_id == PLCS_ACTION_INJECT_ALLOW) {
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

  // reset the global action state
  wls_actions_reset();
}
