// need to add copyright header!

#include <stdio.h>
#include <sys/time.h>
#include <time.h>
#include <unistd.h>

#include <mjson.h>

#include <dd/http_client.h>

#include "telemetry.h"

#define AGENT_DEFAULT_PORT 8126
#define AGENT_DEFAULT_HOST "127.0.0.1"
#define AGENT_UNIX_DOMAIN_SOCKET_PATH "/var/run/datadog/apm.socket"

#define AGENT_PORT_ENV_VAR "DD_AGENT_PORT"
#define AGENT_HOST_ENV_VAR "DD_AGENT_HOST"

#define TELEMETRY_CLIENT_CONNECT_TIMEOUT_MS 1000
#define TELEMETRY_CLIENT_TIMEOUT_MS 1000

#define TELEMETRY_BODY_BUF_SIZE 2048

#define API_VERSION "v2"

telemetry_client_t global_client = {0};

static dd_http_client *initialize_http_client(ctx_t *ctx) {
  dd_http_client *http_client =
      http_client_new(TELEMETRY_CLIENT_CONNECT_TIMEOUT_MS, TELEMETRY_CLIENT_TIMEOUT_MS);
  if (!http_client) {
    debug_println(ctx, "failed to create HTTP client");
    return NULL;
  }

  if (access(AGENT_UNIX_DOMAIN_SOCKET_PATH, F_OK) == 0) {
    debug_println(ctx, "connect telemetry client using UDS %s", AGENT_UNIX_DOMAIN_SOCKET_PATH);
    http_client_configure_transport_uds(http_client, AGENT_UNIX_DOMAIN_SOCKET_PATH);
  } else {
    uint16_t port = AGENT_DEFAULT_PORT;
    const char *host = AGENT_DEFAULT_HOST;

    const char *env;
    if ((env = getenv(AGENT_PORT_ENV_VAR))) {
      port = (uint16_t)atoi(env);
    }
    if ((env = getenv(AGENT_HOST_ENV_VAR))) {
      host = env;
    }

    debug_println(ctx, "connect telemetry client using TCP on %s:%d", host, port);
    http_client_configure_transport_tcp(http_client, host, port);
  }

  return http_client;
}

static void initialize_telemetry(ctx_t *ctx, telemetry_client_t *client) {
  dd_http_client *http_client = initialize_http_client(ctx);
  if (!http_client) {
    client->status = TELEMETRY_STATUS_ERROR;
    debug_println(ctx, "Failed to initialize telemetry HTTP client");
    return;
  }

  client->http_client = http_client;
  client->status = TELEMETRY_STATUS_OK;
}

void telemetry_client_release() {
  if (global_client.http_client) {
    http_client_release(global_client.http_client);
  }
  global_client.status = TELEMETRY_STATUS_UNINITIALIZED;
}

void telemetry_incr(ctx_t *ctx, dd_telemetry_metric metric) {
  if (global_client.status == TELEMETRY_STATUS_UNINITIALIZED) {
    initialize_telemetry(ctx, &global_client);
  }

  // Don't try to send telemetry again if an issue was encountered previously
  if (global_client.status == TELEMETRY_STATUS_ERROR) {
    return;
  }

  if (!telemetry_client_incr(ctx, &global_client, metric)) {
    global_client.status = TELEMETRY_STATUS_ERROR;
    debug_println(ctx, "unable to increment the telemetry metric '%s'", metric.name);
  }
}

static int mjson_tags_printer(mjson_print_fn_t fn, void *fndata, va_list *ap) {
  const char **tags = va_arg(*ap, const char **);
  if (!tags) {
    return mjson_printf(fn, fndata, "[]");
  }

  int count = 0;
  count += mjson_printf(fn, fndata, "[");
  for (int i = 0; tags[i] != NULL; i++) {
    const char *fmt = (tags[i + 1] != NULL) ? "%Q," : "%Q";
    count += mjson_printf(fn, fndata, fmt, tags[i]);
  }
  count += mjson_printf(fn, fndata, "]");

  return count;
}

int telemetry_client_incr(ctx_t *ctx, telemetry_client_t *client, dd_telemetry_metric metric) {
  time_t now = time(NULL);

  char content[TELEMETRY_BODY_BUF_SIZE];
  int content_len = mjson_snprintf(
      content, sizeof(content),
      "{\n"
      "    \"api_version\": \"" API_VERSION
      "\",\n"
      "    \"request_type\": \"generate-metrics\",\n"
      "    \"seq_id\": 1,\n"
      "    \"runtime_id\": \"unknown\",\n"
      "    \"tracer_time\": %ld,\n"
      "    \"payload\": {\n"
      "        \"namespace\": \"tracers\",\n"
      "        \"series\": [\n"
      "            {\n"
      "                \"metric\": %Q,\n"
      "                \"tags\": %M,\n"
      "                \"points\": [\n"
      "                    [\n"
      "                        %ld,\n"
      "                        1\n"
      "                    ]\n"
      "                ],\n"
      "                \"type\": \"count\",\n"
      "                \"common\": true\n"
      "            }\n"
      "        ]\n"
      "    },\n"
      "    \"application\": {\n"
      "        \"service_name\": \"unknown\",\n"
      "        \"tracer_version\": \"unknown\",\n"
      "        \"language_name\": \"unknown\",\n"
      "        \"language_version\": \"unknown\"\n"
      "    },\n"
      "    \"host\": {\n"
      "        \"hostname\": \"unknown\"\n"
      "    }\n"
      "}",
      now, metric.name, mjson_tags_printer, metric.tags, now
  );

  const char *headers[] = {
      "Content-Type: application/json", "DD-Telemetry-Request-Type: generate-metrics",
      NULL  // NULL-terminated
  };

  dd_http_client_request request = {
      .path = "/telemetry/proxy/api/" API_VERSION "/apmtelemetry",
      .content = content,
      .conten_len = content_len,
      .method = "POST",
      .headers = headers
  };
  dd_http_client_response response = {0};

  if (!http_client_send(ctx, client->http_client, &request, &response)) {
    debug_println(ctx, "unable to send the HTTP telemetry request: %s", ctx->error);
    return 0;
  }

  if (response.status_code < 200 || response.status_code >= 300) {
    debug_println(ctx, "invalid status code received: %d", response.status_code);
    return 0;
  }

  return 1;
}
