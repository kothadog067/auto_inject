#pragma once

#include <dd/inject.h>

#define TELEMETRY_INCR(metric_name, metric_tag)                                                    \
  telemetry_incr(                                                                                  \
      &ctx, (dd_telemetry_metric                                                                   \
            ){.name = metric_name,                                                                 \
              .tags =                                                                              \
                  (const char *[]){                                                                \
                      metric_tag,                                                                  \
                      NULL,                                                                        \
                  }}                                                                               \
  )

typedef struct {
  const char *name;
  const char **tags;  // NULL terminated array of tags
} dd_telemetry_metric;

void telemetry_incr(ctx_t *ctx, dd_telemetry_metric metric);
void telemetry_client_release();
