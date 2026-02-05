#pragma once

/**
 * @brief initialize the runtime id.
 *
 * @return bool result of attempting to generate a uuid
 */
bool runtime_id_init(void);

/**
 * @brief get the runtime id.
 *
 * @return const char*
 */
const char *get_runtime_id(void);
