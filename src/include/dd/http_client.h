/** @ingroup modules
 * @file
 * @brief The http_client module provides an http client, primarily used for
 *   communication with the agent such as telemetry.
 */

#pragma once

#include <stdint.h>

#include <dd/inject.h>

typedef struct {
  const char *path;
  const char *method;
  const char *content;
  int conten_len;
  const char **headers;  // NULL terminated array of headers
} dd_http_client_request;

typedef struct {
  int status_code;
} dd_http_client_response;

typedef struct http_client_t dd_http_client;

dd_http_client *
http_client_new(ctx_t *ctx, const char *base_url, long connect_timeout_ms, long timeout_ms);
void http_client_release(dd_http_client *client);
int http_client_send(
    ctx_t *ctx,
    dd_http_client *client,
    dd_http_client_request *request,
    dd_http_client_response *response
);
