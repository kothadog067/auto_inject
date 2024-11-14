#pragma once

#include <errno.h>
#include <stdio.h>
#include <string.h>

typedef struct ctx_t {
  // debug flag
  int is_debug;
  // error flag, not zero if we encountered an error
  int is_error;
  // A static string describing the error.
  const char *error;
} ctx_t;

#define debug_println(ctx, ...)                                                \
  {                                                                            \
    if ((ctx)->is_debug) {                                                     \
      fprintf(stderr, "[datadog_preload_hook] ");                              \
      fprintf(stderr, __VA_ARGS__);                                            \
      fprintf(stderr, "\n");                                                   \
    }                                                                          \
  }

void ctx_set_errno(ctx_t *ctx) {
  ctx->is_error = 1;
  ctx->error = strerror(errno);
}
