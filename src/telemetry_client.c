#define _GNU_SOURCE
#include <stdbool.h>
#include <stdio.h>

#include <dd/log.h>
#include <dd/os_compat.h>
#include <dd/platform.h>
#include <dd/strings.h>
#include <dd/telemetry_client.h>

#define AGENT_DEFAULT_HOST "localhost"
#define TRACE_AGENT_DEFAULT_PORT 8126
#define TRACE_AGENT_UNIX_DOMAIN_SOCKET_PATH "/var/run/datadog/apm.socket"

#define AGENT_HOST_ENV_VAR "DD_AGENT_HOST"
#define TRACE_AGENT_URL_ENV_VAR "DD_TRACE_AGENT_URL"
#define TRACE_AGENT_PORT_ENV_VAR "DD_TRACE_AGENT_PORT"

#define TELEMETRY_CLIENT_CONNECT_TIMEOUT_MS 1000
#define TELEMETRY_CLIENT_TIMEOUT_MS 1000

#define TELEMETRY_URL_BUF_SIZE 1024

#define STRINGIFY(x) #x
#define TOSTRING(x) STRINGIFY(x)

static bool get_agent_url(char *url_buf, size_t url_buf_size) {
  const char *url_str = getenv(TRACE_AGENT_URL_ENV_VAR);
  if (url_str) {
    return strncpy_safer(url_buf, url_str, url_buf_size);
  }

  const char *host_str = getenv(AGENT_HOST_ENV_VAR);
  const char *port_str = getenv(TRACE_AGENT_PORT_ENV_VAR);
  if (host_str || port_str) {
    const char *host = host_str ? host_str : AGENT_DEFAULT_HOST;
    uint16_t port = port_str ? (uint16_t)atoi(port_str) : TRACE_AGENT_DEFAULT_PORT;

    return snprintf_safer(url_buf, url_buf_size, "http://%s:%d", host, port);
  }

#ifndef _WIN32
  if (access(TRACE_AGENT_UNIX_DOMAIN_SOCKET_PATH, F_OK) == 0) {
    return strncpy_safer(url_buf, "unix://" TRACE_AGENT_UNIX_DOMAIN_SOCKET_PATH, url_buf_size);
  }
#endif

  return strncpy_safer(
      url_buf, "http://" AGENT_DEFAULT_HOST ":" TOSTRING(TRACE_AGENT_DEFAULT_PORT), url_buf_size
  );
}

static dd_http_client *initialize_http_client(void) {
  char url_buf[TELEMETRY_URL_BUF_SIZE];
  if (!get_agent_url(url_buf, sizeof(url_buf))) {
    DD_LOG_WARNING("failed to get agent URL, the URL buffer is too small");
    return NULL;
  }

  DD_LOG_DEBUG("using agent URL: %s", url_buf);

  dd_http_client *http_client =
      http_client_new(url_buf, TELEMETRY_CLIENT_CONNECT_TIMEOUT_MS, TELEMETRY_CLIENT_TIMEOUT_MS);
  if (!http_client) {
    DD_LOG_WARNING("failed to create HTTP client");
    return NULL;
  }

  return http_client;
}

bool telemetry_client_initialize(telemetry_client_t *client) {
  dd_http_client *http_client = initialize_http_client();
  if (!http_client) {
    DD_LOG_WARNING("failed to initialize telemetry HTTP client");
    return false;
  }

  client->http_client = http_client;

  const char *platform = NULL;
  switch (config_injection_platform()) {
    case PLATFORM_DOCKER:
      platform = PLATFORM_DOCKER_STR;
      break;
    case PLATFORM_K8S:
      platform = PLATFORM_K8S_STR;
      break;
    case PLATFORM_HOST:
      platform = PLATFORM_HOST_STR;
      break;
  }

  snprintf(
      client->base_tags_json, sizeof(client->base_tags_json),
      "\"injector_version:" INJECT_VERSION "\",\"%s\"", platform
  );

  return true;
}

bool telemetry_client_send(
    telemetry_client_t *client,
    const char *path,
    const char *content,
    int content_len,
    dd_http_client_header *headers,
    int header_count
) {
  if (content_len < 0) {
    DD_LOG_WARNING("telemetry body formatting failed");
    return false;
  }

  dd_http_client_request request = {
      .path = path,
      .content = content,
      .conten_len = content_len,
      .method = "POST",
      .headers = NULL,
  };

  for (int i = 0; i < header_count; i++) {
    if (!http_client_headers_add(&request, headers[i])) {
      goto error_cleanup;
    }
  }

  dd_http_client_response response = {0};

  result res = http_client_send(client->http_client, &request, &response);
  http_client_request_release(&request);

  if (is_error(res)) {
    DD_LOG_WARNING("unable to send the HTTP telemetry request: %s", res.msg);
    return false;
  }

  if (response.status_code < 200 || response.status_code >= 300) {
    DD_LOG_WARNING("invalid status code received: %d", response.status_code);
    return false;
  }

  return true;

error_cleanup:
  http_client_request_release(&request);
  return false;
}

void telemetry_client_release(telemetry_client_t *client) {
  if (client->http_client) {
    http_client_release(client->http_client);
    client->http_client = NULL;
  }
}
