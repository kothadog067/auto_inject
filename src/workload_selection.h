#pragma once

// external functions (declared here, defined in another translation unit)
/**
 * @brief this function registers the actions available by the injector
 *
 */
void wls_actions_init(void);

/**
 * @brief returns the current state of the injection allow/deny policy
 * For now this should be called AFTER an evaluation of the policies.
 *
 * @param final Indicating that this is the final evaluation, at this point we no longer care if
 * some evaluation results are not definitive. we simply use the highest definitive result we’ve got
 * with the information available so far.
 * @return true if you should inject
 * @return false if you SHOULDN'T inject
 */
bool wls_action_injection_state(bool final);
