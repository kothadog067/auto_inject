#include <dd/policies/policies.h>
#include "workload_selection_priorities.h"

/**
 * @brief
 *
 * @param res
 * @param values
 * @param value_len
 * @param description
 * @param action_id
 * @return
 */
plcs_errors action_allow_deny_injection(
    plcs_evaluation_result res,
    char *values[],
    size_t value_len,
    const char *description,
    int action_id
);

/**
 * @brief when processing a policy we want to make sure we don't accidently
 * make a decision before we had an opportunity to get all the information.
 * This function will allow us to monitor the policy priority and decide
 * if we should take on the action or wait.
 *
 * @param priority
 */
void wls_action_set_current_policy_priority(wls_policies_priority priority);

/**
 * @brief between each evaluation we need to be able to set the policy
 * evaluation state to the original because it might hold stale results
 *
 */
void wls_actions_reset(void);
