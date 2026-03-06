#pragma once

#include <time.h>

#include <dd/telemetry_client.h>

#define TELEMETRY_SEND_METRIC(metric_name, metric_type, val, ...)                                  \
  do {                                                                                             \
    const char *tags[] = {TELEMETRY_TAGS(__VA_ARGS__)};                                            \
    dd_telemetry_client_metric_point telemetry_point = {.timestamp = time(NULL), .value = val};    \
    telemetry_send_metric((dd_telemetry_client_metric){                                            \
        .name = metric_name,                                                                       \
        .type = metric_type,                                                                       \
        .common = true,                                                                            \
        .points = (const dd_telemetry_client_metric_point *[]){&telemetry_point, NULL},            \
        .tags = tags                                                                               \
    });                                                                                            \
  } while (0)

#define TELEMETRY_TAGS(...) __VA_OPT__(__VA_ARGS__, ) NULL

#define TELEMETRY_INCR_DEFAULT 1
#define TELEMETRY_INCR(metric_name, ...)                                                           \
  TELEMETRY_SEND_METRIC(metric_name, METRIC_TYPE_COUNTER, TELEMETRY_INCR_DEFAULT, __VA_ARGS__)

#define TELEMETRY_DISTRIBUTION(metric_name, val, ...)                                              \
  TELEMETRY_SEND_METRIC(metric_name, METRIC_TYPE_DISTRIBUTION, val, __VA_ARGS__)

#define MAX_TAG_SIZE 256

#define TELEMETRY_TAG(varname, fmt, ...)                                                           \
  char varname[MAX_TAG_SIZE];                                                                      \
  snprintf(varname, sizeof(varname), fmt, __VA_ARGS__)

void telemetry_send_metric(dd_telemetry_client_metric metric);
void telemetry_release(void);

void telemetry_send_injection_metadata(const injection_metadata_t *meta);
