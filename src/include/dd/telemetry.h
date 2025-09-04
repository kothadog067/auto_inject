#pragma once

#include <dd/inject.h>
#include <stdbool.h>
#include <time.h>

#define TELEMETRY_SEND(metric_name, metric_type, val, ...)                                         \
  do {                                                                                             \
    const char *tags[] = {TELEMETRY_TAGS(__VA_ARGS__)};                                            \
    dd_telemetry_metric_point telemetry_point = {.timestamp = time(NULL), .value = val};           \
    telemetry_send((dd_telemetry_metric){                                                          \
        .name = metric_name,                                                                       \
        .type = metric_type,                                                                       \
        .common = true,                                                                            \
        .points = (const dd_telemetry_metric_point *[]){&telemetry_point, NULL},                   \
        .tags = tags                                                                               \
    });                                                                                            \
  } while (0)

#define TELEMETRY_TAGS(...) __VA_OPT__(__VA_ARGS__, ) NULL

#define TELEMETRY_INCR_DEFAULT 1
#define TELEMETRY_INCR(metric_name, ...)                                                           \
  TELEMETRY_SEND(metric_name, METRIC_TYPE_COUNTER, TELEMETRY_INCR_DEFAULT, __VA_ARGS__)

#define TELEMETRY_DISTRIBUTION(metric_name, val, ...)                                              \
  TELEMETRY_SEND(metric_name, METRIC_TYPE_DISTRIBUTION, val, __VA_ARGS__)

#define MAX_TAG_SIZE 256

#define TELEMETRY_TAG(varname, fmt, ...)                                                           \
  char varname[MAX_TAG_SIZE];                                                                      \
  snprintf(varname, sizeof(varname), fmt, ##__VA_ARGS__)

typedef enum {
  METRIC_TYPE_COUNTER,
  METRIC_TYPE_DISTRIBUTION,
} dd_telemetry_metric_type;

typedef struct {
  time_t timestamp;
  double value;
} dd_telemetry_metric_point;

typedef struct {
  const char *name;
  const dd_telemetry_metric_point **points;  // NULL terminated array of points
  const char **tags;                         // NULL terminated array of tags
  dd_telemetry_metric_type type;
  bool common;
} dd_telemetry_metric;

void telemetry_send(dd_telemetry_metric metric);
void telemetry_client_release();
