/** @ingroup modules
 * @file
 * @brief [REFACTOR] The inject module contains junk that didn't fit elsewhere. It should
 *   be refactored away.
 */

#pragma once

#include <errno.h>
#include <string.h>
#include <unistd.h>

#define ARRAY_LENGTH(a) (sizeof(a) / sizeof(a[0]))

#define ctx_set_error(ctx, error_msg)                                                              \
  {                                                                                                \
    ctx->is_error = 1;                                                                             \
    ctx->error = error_msg;                                                                        \
  }

#define SUB_CTX(parent_ctx)                                                                        \
  (ctx_t) {                                                                                        \
    .is_error = 0, .error = NULL,                                                                  \
  }

#define ctx_set_errno(ctx)                                                                         \
  {                                                                                                \
    ctx->is_error = 1;                                                                             \
    ctx->error = strerror(errno);                                                                  \
  }

typedef struct ctx_t {
  int is_error;       // error flag, not zero if we encountered an error
  const char *error;  // a static string describing the error
} ctx_t;
