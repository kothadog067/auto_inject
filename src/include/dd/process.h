#pragma once

#include <stdbool.h>

#include <dd/inject.h>
#include <inttypes.h>

result init_process();

typedef struct args {
  const int argc;
  const char *const *const argv;
} args_t;

/**
 * @brief process_get_args retrieves the program's argv and argc.
 * The function examines the process's stack and attempts to find argv and argc.
 *
 */
const args_t *process_args();

/**
 * @brief is_environ_original_envp reports whether we have access to the process's original envp
 * pointer For some instrumentation, we need to modify the environment and re-exec the process. In
 * order to do this, we require the process's original envp pointer. This allows us to determine if
 * we have it, and therefore whether we can perform a re-exec.
 *
 * TODO: This should be encapsulated within the process module, and should disappear from
 * the public interface as we move more functionality into the process module.
 */
bool is_environ_original_envp();

/**
 * @brief get the command line of the current process.
 *
 * @return const char*
 */
const char *process_command_line();

/**
 * @brief get the process creation time in milliseconds since epoch.
 *
 * @return int64_t
 */
int64_t process_create_time_millis();
