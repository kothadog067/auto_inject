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

dd_http_client *http_client_new();
void http_client_release(dd_http_client *client);
void http_client_configure_transport_uds(dd_http_client *client, const char *socket_path);
void http_client_configure_transport_tcp(dd_http_client *client, const char *host, uint16_t port);
int http_client_send(
    ctx_t *ctx,
    dd_http_client *client,
    dd_http_client_request *request,
    dd_http_client_response *response
);
