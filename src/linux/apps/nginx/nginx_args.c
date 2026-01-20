#define _GNU_SOURCE

#include "nginx_args.h"

#include <dd/log.h>
#include <dd/telemetry.h>
#include <limits.h>
#include <stdlib.h>
#include <string.h>

static char **nginx_modify_existing_g_flag(
    args_t *args,
    const char *load_module_directive,
    int existing_g_index,
    int *out_argc
) {
  const char *existing_value = args->argv[existing_g_index + 1];
  if (!existing_value) {
    DD_LOG_ERROR("found -g flag but no value");
    TELEMETRY_INCR("inject.error", "reason:invalid_g_flag");
    return NULL;
  }

  // Allocate space for: "load_module ...; " + existing_value
  size_t merged_len = strlen(load_module_directive) + 1 + strlen(existing_value) + 1;
  char *merged_g_value = malloc(merged_len);
  if (!merged_g_value) {
    DD_LOG_ERROR("failed to allocate memory for merged -g value");
    TELEMETRY_INCR("inject.error", "reason:malloc_failed");
    return NULL;
  }
  snprintf(merged_g_value, merged_len, "%s %s", load_module_directive, existing_value);
  DD_LOG_DEBUG("merged -g value: %s", merged_g_value);

  // Copy args but replace the -g value
  char **new_args = calloc((size_t)args->argc + 1, sizeof(char *));
  if (!new_args) {
    DD_LOG_ERROR("failed to allocate memory for new args");
    free(merged_g_value);
    TELEMETRY_INCR("inject.error", "reason:malloc_failed");
    return NULL;
  }

  for (int i = 0; i < args->argc; ++i) {
    if (i == existing_g_index + 1) {
      new_args[i] = merged_g_value;
    } else {
      new_args[i] = args->argv[i];
    }
  }
  new_args[args->argc] = NULL;
  *out_argc = args->argc;

  return new_args;
}

static char **nginx_add_new_g_flag(args_t *args, const char *load_module_directive, int *out_argc) {
  DD_LOG_DEBUG("no existing -g found, adding new one");

  // Allocate persistent memory for the directive
  char *g_value = malloc(strlen(load_module_directive) + 1);
  if (!g_value) {
    DD_LOG_ERROR("failed to allocate memory for -g value");
    TELEMETRY_INCR("inject.error", "reason:malloc_failed");
    return NULL;
  }
  strcpy(g_value, load_module_directive);

  char **new_args = calloc((size_t)args->argc + 3, sizeof(char *));
  if (!new_args) {
    DD_LOG_ERROR("failed to allocate memory for new args");
    free(g_value);
    TELEMETRY_INCR("inject.error", "reason:malloc_failed");
    return NULL;
  }

  // Copy original argv contents
  for (int i = 0; i < args->argc; ++i) {
    new_args[i] = args->argv[i];
  }
  new_args[args->argc] = (char *)"-g";
  new_args[args->argc + 1] = g_value;
  new_args[args->argc + 2] = NULL;
  *out_argc = args->argc + 2;

  return new_args;
}

char **nginx_build_args_with_module(args_t *args, const char *nginx_module, int *out_argc) {
  if (!args || !nginx_module || !out_argc) {
    DD_LOG_ERROR("invalid arguments to nginx_build_args_with_module");
    return NULL;
  }

  char load_module_directive[PATH_MAX];
  snprintf(load_module_directive, sizeof(load_module_directive), "load_module %s;", nginx_module);

  // Scan existing arguments to find the LAST -g flag
  // When multiple -g flags exist, we only modify the last one
  int existing_g_index = -1;
  for (int i = 0; i < args->argc - 1; ++i) {
    if (args->argv[i] && strncmp(args->argv[i], "-g", sizeof("-g")) == 0) {
      existing_g_index = i;
      DD_LOG_DEBUG("found existing -g at index %d with value: %s", i, args->argv[i + 1]);
      // Don't break - continue to find the LAST -g flag
    }
  }

  if (existing_g_index >= 0) {
    return nginx_modify_existing_g_flag(args, load_module_directive, existing_g_index, out_argc);
  } else {
    return nginx_add_new_g_flag(args, load_module_directive, out_argc);
  }
}
