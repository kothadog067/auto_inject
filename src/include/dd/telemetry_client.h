#pragma once

#include <dd/http_client.h>

#define BASE_TAGS_JSON_SIZE 256

typedef struct {
  dd_http_client *http_client;
  char base_tags_json[BASE_TAGS_JSON_SIZE];  // pre-formatted JSON: e.g. "\"tag1\",\"tag2\""
} telemetry_client_t;

bool telemetry_client_initialize(telemetry_client_t *client);
void telemetry_client_release(telemetry_client_t *client);

bool telemetry_client_send(
    telemetry_client_t *client,
    const char *path,
    const char *content,
    int content_len,
    dd_http_client_header *headers,
    int header_count
);
