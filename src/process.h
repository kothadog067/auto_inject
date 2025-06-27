#pragma once

#include <dd/inject.h>
#include <dd/process.h>
#include <stdio.h>

/**
 * @brief process_get_args retrieves the program's argv and argc.
 * The function examines the process's stack and attempts to find argv and argc.
 *
 * @param args points to an args_t instance which will be filled in by process_get_args if it finds
 * argv and argc.
 */
bool process_get_args(args_t *args, size_t args_max_size);

/**
 * @brief read_args reads argc/argv from a specified region and populates args.
 *
 * @param args points to an args_t instance which will be filled in if read_args finds argv and
 * argc.
 * @param end_of_argv must point to the last element of argv in the process's stack.
 * @param argc_max must be the maximum number of possible args allowed by the process.
 */
result read_args(args_t *args, void **end_of_argv, int argc_max);

/**
 * @brief parse_starttime parses a proc_pid_stat(5) file, returning the starttime (22) field.
 * @param f should be a file opened for read to the start of the proc_pid_stat(5) file.
 * @return start time of the process in terms of "ticks" since boot
 */
int64_t parse_starttime(FILE *f);

/**
 * @brief set_process_command_line creates and caches the command line from args.
 */
result set_process_command_line(args_t *args, size_t args_max_size);

/**
 * @brief calculates and caches the process create time.
 */
result set_process_create_time_millis();
