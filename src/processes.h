#pragma once

#include <dd/inject.h>
#include <dd/processes.h>

/**
 * @brief read_args reads argc/argv from a specified region and populates args.
 *
 * @param args points to an args_t instance which will be filled in if read_args finds argv and
 * argc.
 * @param end_of_argv must point to the last element of argv in the process's stack.
 * @param argc_max must be the maximum number of possible args allowed by the process.
 */
result read_args(args_t *args, void **end_of_argv, int argc_max);
