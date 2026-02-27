#pragma once

#include <dd/process.h>

/**
 * @brief Build new argument array for nginx with load_module directive
 *
 * This function handles the nginx -g flag correctly by:
 * - Adding a new -g flag if it doesn't exist
 * - Prepending to the existing -g value if it already exists
 *
 * Note: we merge into a single -g directive to keep argument handling simple
 *
 * @param args Original process arguments
 * @param nginx_module Path to the nginx module to load
 * @return Newly allocated args_t (caller must free with nginx_free_args), or NULL on error
 */
args_t *nginx_build_args_with_module(const args_t *args, const char *nginx_module);

/**
 * @brief Free an args_t returned by nginx_build_args_with_module
 *
 * @param args The args_t to free (safe to call with NULL)
 */
void nginx_free_args(args_t *args);
