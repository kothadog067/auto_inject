#pragma once

#include <dd/inject.h>

#define MAX_TAG_SIZE 256

#define TELEMETRY_INCR(metric_name, ...)                                                  \
  do {                                                                                             \
    const char *tags[] = {__VA_ARGS__, NULL};                                                      \
    telemetry_incr((dd_telemetry_metric){.name = metric_name, .tags = tags});            \
  } while (0)

#define TELEMETRY_TAG(varname, fmt, ...)                                                           \
  char varname[MAX_TAG_SIZE];                                                                      \
  snprintf(varname, sizeof(varname), fmt, __VA_ARGS__)

typedef struct {
  const char *name;
  const char **tags;  // NULL terminated array of tags
} dd_telemetry_metric;

void telemetry_incr(dd_telemetry_metric metric);
void telemetry_client_release();
