#pragma once

/**
 * @brief initialize the runtime module.
 *
 * @return const char*
 */
void runtime_init();

/**
 * @brief get the runtime id.
 *
 * @return const char*
 */
const char *runtime_id();

/**
 * @brief get the language name.
 *
 * @return const char*
 */
const char *runtime_language_name();

/**
 * @brief get the language version.
 *
 * @return const char*
 */
const char *runtime_language_version();