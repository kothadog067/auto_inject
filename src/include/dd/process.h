#pragma once

#include <stdbool.h>

bool process_init(void);

typedef struct args {
  int argc;
  char **argv;
} args_t;

/**
 * @brief process_get_args retrieves the program's argv and argc.
 * The function examines the process's stack and attempts to find argv and argc.
 */
args_t *process_get_args();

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
 * @brief process_main_exec_path returns the path to the main executable of the process.
 */
char *process_main_exec_path();

/**
 * @brief execv_self re-executes the current process with its original arguments.
 * This is required when LD_PRELOAD needs to be set, as it must be set before the process starts.
 * Returns true if successful, false otherwise.
 */
bool execv_self();
