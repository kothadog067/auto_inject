#pragma once

#include <stdbool.h>

#include <dd/arena.h>

/**
 * @brief Get an environment variable or a default value.
 *
 * @param name The name of the environment variable.
 * @param default The default value if the environment variable is not set.
 * @return const char*
 */
#define GETENV_OR(name, default) (getenv(name) ? getenv(name) : default)

/**
 * @brief Environment variable.
 *
 * This is a linked list of environment variables.
 * It is used to store the environment variables for the SDK injection.
 */
typedef struct env_t {
  const char *name;
  const char *value;
  struct env_t *next;
} env_t;

/**
 * @brief Add an environment variable to the list.
 *
 * @param envs  The list of environment variables.
 * @param arena The arena to allocate the environment variable from.
 * @param name  The name of the environment variable.
 * @param value The value of the environment variable.
 * @return env_t*
 */
env_t *envs_add(env_t **envs, arena_t *arena, const char *name, const char *value);

/**
 * @brief Get an environment variable from the list.
 *
 * @param envs The list of environment variables.
 * @param name The name of the environment variable.
 * @return env_t*
 */
env_t *envs_get(env_t *envs, const char *name);

/**
 * @brief Get the number of environment variables in the list.
 *
 * @param envs The list of environment variables.
 * @return size_t
 */
size_t envs_count(env_t *envs);

/**
 * @brief Inject the environment variables into the process.
 *
 * @param envs The list of environment variables language-specific.
 */
void envs_injector_inject(env_t *envs);

/**
 * @brief Inject the environment variables into the process using the Go process.
 */
void envs_injector_inject_using_go();

/**
 * @brief Merge a new value to an existing environment variable. If the environment variable is not
 * set, the new value is returned.
 *
 * @param arena The arena to allocate the environment variable from.
 * @param env_name The name of the environment variable.
 * @param env_value The value of the environment variable.
 * @param sep The separator between the previous value and the new value.
 * @return char*
 */
const char *
envs_merge_env(arena_t *arena, const char *env_name, const char *env_value, const char *sep);
