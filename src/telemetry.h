#pragma once

#include <stdbool.h>

#include <dd/http_client.h>
#include <dd/inject.h>
#include <dd/telemetry.h>

typedef enum {
  TELEMETRY_STATUS_UNINITIALIZED,
  TELEMETRY_STATUS_DISABLED,
  TELEMETRY_STATUS_OK,
  TELEMETRY_STATUS_ERROR,
} telemetry_status_t;

#define MAX_BASE_TAGS 16

typedef struct {
  telemetry_status_t status;
  dd_http_client *http_client;
  const char *base_tags[MAX_BASE_TAGS];  // NULL terminated array of base tags

  const char *dd_external_env;
  const char *dd_entity_id;
} telemetry_client_t;

typedef struct {
  const char **tags;
  const char **base_tags;
} combined_tags_t;

#define MJSON_CTX(_client, _payload)                                                               \
  (mjson_ctx_t) {                                                                                  \
    .client = (_client), .payload = (_payload)                                                     \
  }

typedef struct {
  telemetry_client_t *client;
  void *payload;
} mjson_ctx_t;

bool telemetry_client_send(telemetry_client_t *client, dd_telemetry_metric metric);
bool telemetry_client_send_multi(telemetry_client_t *client, dd_telemetry_metric *metrics[]);

bool telemetry_client_initialize(
    telemetry_client_t *client,
    const char *dd_external_env,
    const char *dd_entity_id
);
