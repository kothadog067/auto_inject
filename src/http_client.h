#pragma once

#include <stdint.h>

#include <dd/http_client.h>
#include <dd/inject.h>

typedef enum {
  HTTP_TRANSPORT_NONE,
  HTTP_TRANSPORT_UDS,
  HTTP_TRANSPORT_TCP,
} http_transport_type_t;

typedef struct {
  const char *socket_path;
} http_transport_uds_t;

typedef struct {
  const char *host;
  uint16_t port;
} http_transport_tcp_t;

typedef struct {
  http_transport_type_t transport_type;
  union {
    http_transport_uds_t uds;
    http_transport_tcp_t tcp;
  } transport;
  long connect_timeout_ms;
  long timeout_ms;
  CURL *curl;
  CURLU *base_url;
} http_client_t;

#define CLIENT(client) ((http_client_t *)(client))
