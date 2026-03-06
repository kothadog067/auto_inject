#pragma once

#include <stdint.h>

#include <dd/http_client.h>
#include <dd/injection_metadata.h>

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
  const char *component;
  const char *component_version;
  injection_result_t result;
  const char *result_reason;
  injection_result_class_t result_class;
  const char *runtime_id;
  const char *command_line;
  int64_t timestamp_millis;
  int64_t create_time_millis;
  const char *language;
} injection_metadata_t;

typedef struct {
  const char *name;
  const dd_telemetry_client_metric_point **points;  // NULL terminated array of points
  const char **tags;                                // NULL terminated array of tags
  dd_telemetry_client_metric_type type;
  bool common;
} dd_telemetry_client_metric;

bool telemetry_client_initialize(telemetry_client_t *client);
void telemetry_client_release(telemetry_client_t *client);

bool telemetry_client_send_metric(telemetry_client_t *client, dd_telemetry_client_metric metric);
bool telemetry_client_send_metric_multi(
    telemetry_client_t *client,
    dd_telemetry_client_metric *metrics[]
);

bool telemetry_client_send_injection_metadata(
    telemetry_client_t *client,
    const injection_metadata_t *metadata
);