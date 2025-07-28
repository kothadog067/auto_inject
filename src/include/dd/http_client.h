#pragma once

#include <dd/inject.h>
#include <stdint.h>

#define MAX_BASE_HEADERS 32

typedef struct {
  const char *value;
  const char *key;
} dd_http_client_header;

typedef struct {
  const char *path;
  const char *method;
  const char *content;
  int conten_len;
  void *headers;
} dd_http_client_request;

typedef struct {
  int status_code;
} dd_http_client_response;

typedef struct http_client_t dd_http_client;

bool http_client_headers_add(dd_http_client_request *req, dd_http_client_header header);

void http_client_headers_release(dd_http_client_request *request);

dd_http_client *http_client_new(const char *base_url, long connect_timeout_ms, long timeout_ms);

void http_client_release(dd_http_client *client);

result_t http_client_send(
    dd_http_client *client,
    dd_http_client_request *request,
    dd_http_client_response *response
);
