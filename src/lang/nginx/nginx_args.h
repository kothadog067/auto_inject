#pragma once

#include <dd/process.h>

/**
 * @brief Build new argument array for nginx with load_module directive
 *
 * This function handles the nginx -g flag correctly by:
 * - Adding a new -g flag if it doesn't exist
 * - Prepending to the existing -g value if it already exists
 *
 * Note: nginx only allows ONE -g directive, so we must merge rather than add a second one
 *
 * @param args Original process arguments
 * @param nginx_module Path to the nginx module to load
 * @param out_argc Output parameter for the new argc value
 * @return Newly allocated argv array (caller must free), or NULL on error
 */
char **nginx_build_args_with_module(args_t *args, const char *nginx_module, int *out_argc);
