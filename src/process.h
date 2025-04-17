#pragma once

#include <dd/inject.h>

typedef struct args {
  int argc;
  char **argv;
} args_t;

void read_args(ctx_t *ctx, args_t *args, void **end_of_argv, int argc_max);
