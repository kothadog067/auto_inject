#pragma once

#include <dd/http_client.h>

#define MAX_BASE_TAGS 16

typedef struct {
  dd_http_client *http_client;
  const char *base_tags[MAX_BASE_TAGS];  // NULL terminated array of base tags
} telemetry_client_t;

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

typedef struct {
  const char *message;
  const char *level;
  uint32_t count;
  const char *stack_trace;
  const char **tags;  // NULL terminated array of tags
  bool is_sensitive;
  bool is_crash;
} dd_telemetry_client_log;

bool telemetry_client_initialize(telemetry_client_t *client);
void telemetry_client_release(telemetry_client_t *client);

bool telemetry_client_send_metric(telemetry_client_t *client, dd_telemetry_client_metric metric);
bool telemetry_client_send_metric_multi(
    telemetry_client_t *client,
    dd_telemetry_client_metric *metrics[]
);

bool telemetry_client_send_log(telemetry_client_t *client, dd_telemetry_client_log log);
bool telemetry_client_send_log_multi(telemetry_client_t *client, dd_telemetry_client_log *logs[]);
