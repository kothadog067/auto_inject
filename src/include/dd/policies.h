#pragma once
#include <stdbool.h>


bool policies_init(void);

/**
 * @brief This function allows the caller to get a bool indicating whether injection is
 * allowed or not.
 *
 * @return bool RESULT_TRUE if injection is allowed, RESULT_FALSE if not
 */
bool allow_injection(void);
