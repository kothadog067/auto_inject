#pragma once

#include <time.h>

#include <dd/telemetry_client.h>

typedef enum {
  METRIC_TYPE_COUNTER,
  METRIC_TYPE_DISTRIBUTION,
} dd_telemetry_client_metric_type;

typedef struct {
  time_t timestamp;
  double value;
} dd_telemetry_client_metric_point;

typedef struct {
  const char *name;
  const dd_telemetry_client_metric_point **points;  // NULL terminated array of points
  const char **tags;                                // NULL terminated array of tags
  dd_telemetry_client_metric_type type;
  bool common;
} dd_telemetry_client_metric;

int telemetry_metric_get_json(
    char *buf,
    size_t size,
    telemetry_client_t *client,
    dd_telemetry_client_metric metric
);
bool telemetry_metric_send(telemetry_client_t *client, dd_telemetry_client_metric metric);
bool telemetry_metric_send_multi(telemetry_client_t *client, dd_telemetry_client_metric *metrics[]);
bool telemetry_metric_send_raw(telemetry_client_t *client, const char *content, int content_len);
