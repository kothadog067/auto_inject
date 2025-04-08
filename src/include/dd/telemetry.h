#pragma once

#include <dd/inject.h>

#define MAX_TAG_SIZE 256

#define TELEMETRY_INCR(cur_ctx, metric_name, ...)                                                  \
  do {                                                                                             \
    ctx_t sub_ctx = SUB_CTX(cur_ctx);                                                              \
    const char *tags[] = {__VA_ARGS__, NULL};                                                      \
    telemetry_incr(&sub_ctx, (dd_telemetry_metric){.name = metric_name, .tags = tags});            \
  } while (0)

#define TELEMETRY_TAG(varname, fmt, ...)                                                           \
  char varname[MAX_TAG_SIZE];                                                                      \
  snprintf(varname, sizeof(varname), fmt, __VA_ARGS__)

typedef struct {
  const char *name;
  const char **tags;  // NULL terminated array of tags
} dd_telemetry_metric;

void telemetry_incr(ctx_t *ctx, dd_telemetry_metric metric);
void telemetry_client_release();
