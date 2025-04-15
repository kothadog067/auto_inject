// need to add copyright header!
#define _GNU_SOURCE
#include <stdbool.h>
#include <stdio.h>
#include <sys/time.h>
#include <time.h>
#include <unistd.h>

#include <mjson.h>

#include <dd/attrs.h>
#include <dd/configuration.h>
#include <dd/http_client.h>

#include "telemetry.h"

#define AGENT_DEFAULT_HOST "localhost"
#define TRACE_AGENT_DEFAULT_PORT 8126
#define TRACE_AGENT_UNIX_DOMAIN_SOCKET_PATH "/var/run/datadog/apm.socket"

#define AGENT_HOST_ENV_VAR "DD_AGENT_HOST"
#define TRACE_AGENT_URL_ENV_VAR "DD_TRACE_AGENT_URL"
#define TRACE_AGENT_PORT_ENV_VAR "DD_TRACE_AGENT_PORT"

#define TELEMETRY_CLIENT_CONNECT_TIMEOUT_MS 1000
#define TELEMETRY_CLIENT_TIMEOUT_MS 1000

#define TELEMETRY_URL_BUF_SIZE 1024
#define TELEMETRY_BODY_BUF_SIZE 2048

#define API_VERSION "v2"

#define STRINGIFY(x) #x
#define TOSTRING(x) STRINGIFY(x)

telemetry_client_t global_client = {0};

__attribute__((format(printf, 3, 4))) static bool
snprintf_safe(char *buf, size_t buf_size, const char *format, ...) {
  va_list args;
  va_start(args, format);
  int written = vsnprintf(buf, buf_size, format, args);
  va_end(args);

  return (written >= 0 && (size_t)written < buf_size) ? true : false;
}

static bool strncpy_safer(char *dest, const char *src, size_t dest_size) {
  size_t src_len = strnlen(src, dest_size);
  if (src_len + 1 > dest_size) {
    return false;
  }
  strncpy(dest, src, dest_size);
  dest[dest_size - 1] = '\0';

  return true;
}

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

    return snprintf_safe(url_buf, url_buf_size, "http://%s:%d", host, port);
  }

  if (access(TRACE_AGENT_UNIX_DOMAIN_SOCKET_PATH, F_OK) == 0) {
    return strncpy_safer(url_buf, "unix://" TRACE_AGENT_UNIX_DOMAIN_SOCKET_PATH, url_buf_size);
  }

  return strncpy_safer(
      url_buf, "http://" AGENT_DEFAULT_HOST ":" TOSTRING(TRACE_AGENT_DEFAULT_PORT), url_buf_size
  );
}

static dd_http_client *initialize_http_client(ctx_t *ctx) {
  char url_buf[TELEMETRY_URL_BUF_SIZE];
  if (!get_agent_url(url_buf, sizeof(url_buf))) {
    debug_println(ctx, "failed to get agent URL, the URL buffer is too small");
    return NULL;
  }

  debug_println(ctx, "using agent URL: %s", url_buf);

  dd_http_client *http_client = http_client_new(
      ctx, url_buf, TELEMETRY_CLIENT_CONNECT_TIMEOUT_MS, TELEMETRY_CLIENT_TIMEOUT_MS
  );
  if (!http_client) {
    debug_println(ctx, "failed to create HTTP client");
    return NULL;
  }

  return http_client;
}

static void initialize_telemetry(ctx_t *ctx, telemetry_client_t *client) {
  const char *telemetry_flag = getenv("DD_INSTRUMENTATION_TELEMETRY_ENABLED");
  if (telemetry_flag && is_falsy(telemetry_flag)) {
    client->status = TELEMETRY_STATUS_DISABLED;
    debug_println(
        ctx, "telemetry is disabled by environment variable DD_INSTRUMENTATION_TELEMETRY_ENABLED"
    );
    return;
  }

  dd_http_client *http_client = initialize_http_client(ctx);
  if (!http_client) {
    client->status = TELEMETRY_STATUS_ERROR;
    debug_println(ctx, "failed to initialize telemetry HTTP client");
    return;
  }

  client->http_client = http_client;
  client->status = TELEMETRY_STATUS_OK;

  client->base_tags[0] = "injector_version:" INJECT_VERSION;
  client->base_tags[1] = "platform:host";

  const char *platform = getenv("DD_INJECT_SENDER_TYPE");
  if (platform) {
    if (strcmp(platform, "docker") == 0) {
      client->base_tags[1] = "platform:docker";
    } else if (strcmp(platform, "k8s") == 0) {
      client->base_tags[1] = "platform:k8s";
    }
  }
}

void telemetry_client_release() {
  if (global_client.http_client) {
    http_client_release(global_client.http_client);
  }
  global_client.status = TELEMETRY_STATUS_UNINITIALIZED;
}

void telemetry_send(ctx_t *ctx, dd_telemetry_metric metric) {
  if (global_client.status == TELEMETRY_STATUS_UNINITIALIZED) {
    initialize_telemetry(ctx, &global_client);
  }

  // Don't try to send telemetry again if an issue was encountered previously
  if (global_client.status == TELEMETRY_STATUS_ERROR ||
      global_client.status == TELEMETRY_STATUS_DISABLED) {
    return;
  }

  if (!telemetry_client_send(ctx, &global_client, metric)) {
    global_client.status = TELEMETRY_STATUS_ERROR;
    debug_println(ctx, "unable to increment the telemetry metric '%s'", metric.name);
  }
}

static int mjson_tags_printer(mjson_print_fn_t fn, void *fndata, va_list *ap) {
  combined_tags_t tags = va_arg(*ap, combined_tags_t);
  if (!tags.base_tags[0] && !tags.tags) {
    return mjson_printf(fn, fndata, "[]");
  }

  int tag_count = 0;
  int count = 0;
  count += mjson_printf(fn, fndata, "[");
  for (int i = 0; tags.base_tags[i] != NULL; i++) {
    const char *fmt = (tag_count++) ? ",%Q" : "%Q";
    count += mjson_printf(fn, fndata, fmt, tags.base_tags[i]);
  }
  for (int i = 0; tags.tags[i] != NULL; i++) {
    const char *fmt = (tag_count++) ? ",%Q" : "%Q";
    count += mjson_printf(fn, fndata, fmt, tags.tags[i]);
  }
  count += mjson_printf(fn, fndata, "]");

  return count;
}

static int mjson_points_printer(mjson_print_fn_t fn, void *fndata, UNUSED va_list *ap) {
  const dd_telemetry_metric_point **points = va_arg(*ap, const dd_telemetry_metric_point **);
  if (!points) {
    return mjson_printf(fn, fndata, "[]");
  }

  int count = 0;
  count += mjson_printf(fn, fndata, "[");
  for (int i = 0; points[i] != NULL; i++) {
    const char *fmt = i ? ",[%ld, %.*g]" : "[%ld, %.*g]";
    count +=
        mjson_printf(fn, fndata, fmt, points[i]->timestamp, 6 /* precision */, points[i]->value);
  }
  count += mjson_printf(fn, fndata, "]");

  return count;
}

int telemetry_client_send(ctx_t *ctx, telemetry_client_t *client, dd_telemetry_metric metric) {
  time_t now = time(NULL);

  combined_tags_t combined_tags = {.tags = metric.tags, .base_tags = client->base_tags};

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
      "                \"points\": %M,\n"
      "                \"type\": %Q,\n"
      "                \"common\": %B\n"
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
      "}\n",
      now, metric.name, mjson_tags_printer, combined_tags, mjson_points_printer, metric.points,
      metric.type == METRIC_TYPE_COUNTER ? "count" : "distribution", metric.common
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
