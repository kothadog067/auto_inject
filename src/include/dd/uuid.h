#pragma once

#include <stdbool.h>

/**
 * @brief generate a uuid.
 *
 * @param uuid The buffer to store the uuid.
 * @return bool true if the uuid was generated successfully, false otherwise.
 */
bool generate_uuid(char uuid[37]);
