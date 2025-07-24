#pragma once

#include <evaluation_result.h>

bool policies_init(void);

/**
 * @brief This function allows the caller to get a EvaluationResult indicating whether injection is
 * allowed or not.
 *
 * @return EvaluationResult RESULT_TRUE if injection is allowed, RESULT_FALSE if not, Result_X if the
 * state is unknown - it is up to the caller to decide how to handle this.
 */
EvaluationResult allow_injection(void);
