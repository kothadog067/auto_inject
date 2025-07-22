#pragma once

#include <boolean_result.h>

bool policies_init(void);

/**
 * @brief This function allows the caller to get a BooleanResult indicating whether injection is
 * allowed or not.
 *
 * @return BooleanResult RESULT_TRUE if injection is allowed, RESULT_FALSE if not, Result_X if the
 * state is unknown - it is up to the caller to decide how to handle this.
 */
BooleanResult allow_injection(void);
