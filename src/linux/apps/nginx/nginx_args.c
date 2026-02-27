#define _GNU_SOURCE

#include "nginx_args.h"

#include <dd/log.h>
#include <dd/telemetry.h>
#include <limits.h>
#include <stdbool.h>
#include <stdlib.h>
#include <string.h>

void nginx_free_args(args_t *args) {
  if (!args) {
    return;
  }
  if (args->argv) {
    for (int i = 0; i < args->argc; ++i) {
      free(args->argv[i]);
    }
    free(args->argv);
  }
  free(args);
}

// Build new args with load_module directive.
// If existing_g_index >= 0, merge with existing -g value at that index.
// If existing_g_index < 0, add new -g flag and value at the end.
static args_t *
nginx_build_new_args(const args_t *args, const char *load_module_directive, int existing_g_index) {
  const bool has_existing_g = existing_g_index >= 0;

  // Validate existing -g flag if present
  if (has_existing_g) {
    if (existing_g_index + 1 >= args->argc) {
      DD_LOG_ERROR("found -g flag but index out of bounds");
      TELEMETRY_INCR("inject.error", "reason:invalid_g_flag");
      return NULL;
    }
    if (!args->argv[existing_g_index + 1]) {
      DD_LOG_ERROR("found -g flag but no value");
      TELEMETRY_INCR("inject.error", "reason:invalid_g_flag");
      return NULL;
    }
  } else {
    DD_LOG_DEBUG("no existing -g found, adding new one");
  }

  // Build the -g value string
  char *g_value = NULL;
  if (has_existing_g) {
    const char *existing_value = args->argv[existing_g_index + 1];
    size_t merged_len = strlen(load_module_directive) + 1 + strlen(existing_value) + 1;
    g_value = malloc(merged_len);
    if (!g_value) {
      DD_LOG_ERROR("failed to allocate memory for merged -g value");
      TELEMETRY_INCR("inject.error", "reason:malloc_failed");
      return NULL;
    }
    snprintf(g_value, merged_len, "%s %s", load_module_directive, existing_value);
    DD_LOG_DEBUG("merged -g value: %s", g_value);
  } else {
    g_value = strdup(load_module_directive);
    if (!g_value) {
      DD_LOG_ERROR("failed to allocate memory for -g value");
      TELEMETRY_INCR("inject.error", "reason:malloc_failed");
      return NULL;
    }
  }

  // Calculate new argc and allocate argv
  int new_argc = has_existing_g ? args->argc : args->argc + 2;
  char **new_argv = calloc((size_t)new_argc + 1, sizeof(char *));
  if (!new_argv) {
    DD_LOG_ERROR("failed to allocate memory for new args");
    free(g_value);
    TELEMETRY_INCR("inject.error", "reason:malloc_failed");
    return NULL;
  }

  // Copy original args, replacing or appending -g value
  int dest = 0;
  for (int i = 0; i < args->argc; ++i) {
    if (has_existing_g && i == existing_g_index + 1) {
      // Replace existing -g value with merged value
      new_argv[dest++] = g_value;
      g_value = NULL;  // Ownership transferred
    } else {
      new_argv[dest] = strdup(args->argv[i]);
      if (!new_argv[dest]) {
        DD_LOG_ERROR("failed to strdup arg %d", i);
        for (int j = 0; j < dest; ++j) {
          free(new_argv[j]);
        }
        free(new_argv);
        free(g_value);
        TELEMETRY_INCR("inject.error", "reason:malloc_failed");
        return NULL;
      }
      dest++;
    }
  }

  // If no existing -g, append new -g flag and value
  if (!has_existing_g) {
    new_argv[dest] = strdup("-g");
    if (!new_argv[dest]) {
      DD_LOG_ERROR("failed to allocate memory for g_flag");
      for (int j = 0; j < dest; ++j) {
        free(new_argv[j]);
      }
      free(new_argv);
      free(g_value);
      TELEMETRY_INCR("inject.error", "reason:malloc_failed");
      return NULL;
    }
    dest++;
    new_argv[dest++] = g_value;
    g_value = NULL;  // Ownership transferred
  }

  args_t *new_args = malloc(sizeof(args_t));
  if (!new_args) {
    DD_LOG_ERROR("failed to allocate memory for args_t");
    for (int i = 0; i < new_argc; ++i) {
      free(new_argv[i]);
    }
    free(new_argv);
    TELEMETRY_INCR("inject.error", "reason:malloc_failed");
    return NULL;
  }
  new_args->argc = new_argc;
  new_args->argv = new_argv;

  return new_args;
}

args_t *nginx_build_args_with_module(const args_t *args, const char *nginx_module) {
  if (!args || !nginx_module) {
    DD_LOG_ERROR("invalid arguments to nginx_build_args_with_module");
    return NULL;
  }

  char load_module_directive[PATH_MAX];
  snprintf(load_module_directive, sizeof(load_module_directive), "load_module %s;", nginx_module);

  // Reverse iterate to find the LAST -g flag (first one found when going backwards)
  // Need at least 3 args for a valid -g flag pair (e.g., "nginx -g value")
  int existing_g_index = -1;
  for (int i = args->argc - 2; i >= 1; --i) {
    if (args->argv[i] && strcmp(args->argv[i], "-g") == 0) {
      const char *g_val = args->argv[i + 1] ? args->argv[i + 1] : "(null)";
      DD_LOG_DEBUG("found existing -g at index %d with value: %s", i, g_val);
      existing_g_index = i;
      break;
    }
  }

  return nginx_build_new_args(args, load_module_directive, existing_g_index);
}
