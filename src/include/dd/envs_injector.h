#pragma once

#include <stdbool.h>

#include <dd/arena.h>

#define ENV_PREPEND true
#define ENV_APPEND false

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
 * @brief Merge our value with the existing value of an environment variable and add it to the list.
 *
 * @param envs The list of environment variables.
 * @param arena The arena to allocate the environment variable from.
 * @param name The name of the environment variable.
 * @param injected_value The value to merge with the existing value.
 * @param separator The separator to use when merging values.
 * @param prepend If true, the new value will be prepended to the existing value.
 * @param max_len The maximum length of the merged value. 0 means no limit.
 * @return env_t*
 */
env_t *envs_merge(
    env_t **envs,
    arena_t *arena,
    const char *name,
    const char *injected_value,
    const char *separator,
    bool prepend,
    size_t max_len
);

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
 * @brief Add injector common environment variables.
 *
 * @params envs Environment variables container.
 * @params arena An arena allocator.
 *
 * @returns `true` if the operation is successfull, `false` otherwise.
 */
bool add_common_envs(env_t **envs, arena_t *arena);
