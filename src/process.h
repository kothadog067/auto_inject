#pragma once

#include <dd/inject.h>
#include <dd/process.h>

/**
 * @brief read_args reads argc/argv from a specified region and populates args.
 *
 * @param ctx will contain an error if read_args is unable to confidently identify argv or argc.
 * @param args points to an args_t instance which will be filled in if read_args finds argv and
 * argc.
 * @param end_of_argv must point to the last element of argv in the process's stack.
 * @param argc_max must be the maximum number of possible args allowed by the process.
 */
void read_args(ctx_t *ctx, args_t *args, void **end_of_argv, int argc_max);
