#pragma once

#include <dd/inject.h>
#include <dd/process.h>

/**
 * @brief read_args reads argc/argv from a specified region and populates args.
 *
 * @param args points to an args_t instance which will be filled in if read_args finds argv and
 * argc.
 */
result read_args(args_t *args);
