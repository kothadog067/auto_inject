#pragma once

#include <stdbool.h>

typedef enum {
  PROCESS_ARGS_MAX_ERROR = -4,
  PROCESS_ENVIRON_IS_BAD = -3,
  PROCESS_ARGS_MISSMATCH_ERROR = -2,
  PROCESS_ARGS_UNINITIALIZED = -1,
  PROCESS_ARGS_PARSED = 0,
  PROCESS_ARGS_STATUS_MAX
} process_args_result_t;

typedef struct args {
  int argc;
  char **argv;
  process_args_result_t status;
} args_t;

/**
 * @brief Initialize the process module.
 *
 * This function performs all required setup for the process module,
 *
 * @return true  if initialization completed successfully.
 *         false if an error occurred during initialization.
 *
 * @note Make sure to call `process_teardown` if the initialization is valid.
 */
bool process_init(void);

/**
 * @brief clean up the process module.
 *
 * This function releases all resources allocated by the process module.
 */
void process_teardown(void);

/**
 * @brief process_get_args retrieves the program's argv and argc.
 * The function examines the process's stack and attempts to find argv and argc.
 */
const args_t *process_get_args(void);

/**
 * @brief is_environ_original_envp reports whether we have access to the process's original envp
 * pointer For some instrumentation, we need to modify the environment and re-exec the process. In
 * order to do this, we require the process's original envp pointer. This allows us to determine if
 * we have it, and therefore whether we can perform a re-exec.
 *
 * TODO: This should be encapsulated within the process module, and should disappear from
 * the public interface as we move more functionality into the process module.
 */
bool is_environ_original_envp(void);

/**
 * @brief process_main_exec_path returns the path to the main executable of the process.
 */
const char *process_main_exec_path(void);

/**
 * @brief process_exe returns the name of the main executable of the process.
 */
const char *process_exe(void);

/**
 * @brief execv_self re-executes the current process with its original arguments.
 * This is required when LD_PRELOAD needs to be set, as it must be set before the process starts.
 * Returns true if successful, false otherwise.
 */
bool execv_self(void);

/**
 * @brief process_get_command_line returns the command line of the process as a single string (argv
 * joined with spaces).
 */
const char *process_get_command_line(void);