#pragma once

#include <dd/inject.h>
#include <dd/telemetry.h>

#include <dd/http_client.h>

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
} telemetry_client_t;

typedef struct {
  const char **tags;
  const char **base_tags;
} combined_tags_t;

int telemetry_client_incr(ctx_t *ctx, telemetry_client_t *client, dd_telemetry_metric metric);
