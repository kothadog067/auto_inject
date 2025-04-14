#pragma once

#include <stdbool.h>
#include <unistd.h>

#define ARRAY_LENGTH(a) (sizeof(a) / sizeof(a[0]))

void debug_print_pre();

__attribute__((format(printf, 1, 2))) void debug_print(const char *format, ...);

__attribute__((format(printf, 1, 2))) void debug_println(const char *format, ...);

#define ctx_set_error(ctx, error_msg)                                                              \
  {                                                                                                \
    ctx->is_error = 1;                                                                             \
    ctx->error = error_msg;                                                                        \
  }

#define SUB_CTX(parent_ctx)                                                                        \
  (ctx_t) {                                                                                        \
    .is_error = 0, .error = NULL,                                                                  \
  }

typedef struct ctx_t {
  int is_error;       // error flag, not zero if we encountered an error
  const char *error;  // a static string describing the error
} ctx_t;


typedef struct error {
  const char *error;
} error;

error error_from_errno();
error error_msg(const char*);
bool is_error(error);
#define error_ok (error){0};

