#pragma once

#include <errno.h>
#include <string.h>
#include <unistd.h>

#define ARRAY_LENGTH(a) (sizeof(a) / sizeof(a[0]))

#define debug_print_pre(ctx)                                                                       \
  { debug_print(ctx, "[datadog_preload_hook][%d] ", getpid()); }

#define debug_print(ctx, ...)                                                                      \
  {                                                                                                \
    if ((ctx)->is_debug) {                                                                         \
      fprintf(stderr, __VA_ARGS__);                                                                \
    }                                                                                              \
  }

#define debug_println(ctx, ...)                                                                    \
  {                                                                                                \
    debug_print_pre(ctx);                                                                          \
    debug_print(ctx, __VA_ARGS__);                                                                 \
    debug_print(ctx, "\n");                                                                        \
  }

#define ctx_set_error(ctx, error_msg)                                                              \
  {                                                                                                \
    ctx->is_error = 1;                                                                             \
    ctx->error = error_msg;                                                                        \
  }

#define SUB_CTX(parent_ctx)                                                                        \
  (ctx_t) {                                                                                        \
    .is_debug = parent_ctx->is_debug, .is_error = 0, .error = NULL,                                \
  }

#define ctx_set_errno(ctx)                                                                         \
  {                                                                                                \
    ctx->is_error = 1;                                                                             \
    ctx->error = strerror(errno);                                                                  \
  }

typedef struct ctx_t {
  int is_debug;       // debug flag
  int is_error;       // error flag, not zero if we encountered an error
  const char *error;  // a static string describing the error
} ctx_t;
