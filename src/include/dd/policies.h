#pragma once

#include <dd/policies/evaluation_result.h>

bool policies_init(void);

/**
 * @brief This function allows the caller to get a plcs_evaluation_result indicating whether
 * injection is allowed or not.
 *
 * @return plcs_evaluation_result RESULT_TRUE if injection is allowed, RESULT_FALSE if not, Result_X
 * if the state is unknown - it is up to the caller to decide how to handle this.
 */
plcs_evaluation_result allow_injection(void);
