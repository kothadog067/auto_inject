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
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/platform.h>
#include <dd/runtime_id.h>

#include "telemetry.h"

#define AGENT_DEFAULT_HOST "localhost"
#define TRACE_AGENT_DEFAULT_PORT 8126
#define TRACE_AGENT_UNIX_DOMAIN_SOCKET_PATH "/var/run/datadog/apm.socket"

#define AGENT_HOST_ENV_VAR "DD_AGENT_HOST"
#define TRACE_AGENT_URL_ENV_VAR "DD_TRACE_AGENT_URL"
#define TRACE_AGENT_PORT_ENV_VAR "DD_TRACE_AGENT_PORT"

#define EXTERNAL_ENV_ENV_VAR "DD_EXTERNAL_ENV"
#define EXTERNAL_ENV_HEADER "Datadog-External-Env"
#define ENTITY_ID_ENV_VAR "DD_ENTITY_ID"
#define ENTITY_ID_HEADER "Datadog-Entity-ID"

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

static dd_http_client *initialize_http_client() {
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

static dd_http_client_header json_content_type_header = {
    .key = "Content-Type",
    .value = "application/json",
};

static dd_http_client_header generate_metrics_request_type_header = {
    .key = "DD-Telemetry-Request-Type",
    .value = "generate-metrics",
};

bool telemetry_client_initialize(
    telemetry_client_t *client,
    const char *dd_external_env,
    const char *dd_entity_id
) {
  client->dd_external_env = dd_external_env;
  client->dd_entity_id = dd_entity_id;
  return true;
}

static void initialize_telemetry(telemetry_client_t *client) {
  if (!config_telemetry_is_enabled()) {
    client->status = TELEMETRY_STATUS_DISABLED;
    DD_LOG_INFO("telemetry is disabled by environment variable DD_INSTRUMENTATION_TELEMETRY_ENABLED"
    );
    return;
  }

  if (!telemetry_client_initialize(
          client, getenv(EXTERNAL_ENV_ENV_VAR), getenv(ENTITY_ID_ENV_VAR)
      )) {
    client->status = TELEMETRY_STATUS_ERROR;
    DD_LOG_WARNING("failed to initialize telemetry client");
    return;
  }

  dd_http_client *http_client = initialize_http_client();
  if (!http_client) {
    client->status = TELEMETRY_STATUS_ERROR;
    DD_LOG_WARNING("failed to initialize telemetry HTTP client");
    return;
  }

  client->http_client = http_client;
  client->status = TELEMETRY_STATUS_OK;

  client->base_tags[0] = "injector_version:" INJECT_VERSION;
  switch (config_injection_platform()) {
    case PLATFORM_DOCKER:
      client->base_tags[1] = PLATFORM_DOCKER_STR;
      break;
    case PLATFORM_K8S:
      client->base_tags[1] = PLATFORM_K8S_STR;
      break;
    case PLATFORM_HOST:
      client->base_tags[1] = PLATFORM_HOST_STR;
      break;
  }
}

void telemetry_client_release() {
  if (global_client.http_client) {
    http_client_release(global_client.http_client);
  }
  global_client.status = TELEMETRY_STATUS_UNINITIALIZED;
}

void telemetry_send(dd_telemetry_metric metric) {
  if (global_client.status == TELEMETRY_STATUS_UNINITIALIZED) {
    initialize_telemetry(&global_client);
  }

  // Don't try to send telemetry again if an issue was encountered previously
  if (global_client.status == TELEMETRY_STATUS_ERROR ||
      global_client.status == TELEMETRY_STATUS_DISABLED) {
    return;
  }

  if (!telemetry_client_send(&global_client, metric)) {
    global_client.status = TELEMETRY_STATUS_ERROR;
    DD_LOG_WARNING("unable to increment the telemetry metric '%s'", metric.name);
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

static int mjson_metrics_printer(mjson_print_fn_t fn, void *fndata, UNUSED va_list *ap) {
  mjson_ctx_t ctx = va_arg(*ap, mjson_ctx_t);
  const dd_telemetry_metric **metrics = (const dd_telemetry_metric **)ctx.payload;

  if (!metrics) {
    return mjson_printf(fn, fndata, "[]");
  }

  int count = 0;
  count += mjson_printf(fn, fndata, "[\n");
  for (int i = 0; metrics[i] != NULL; i++) {
    if (i) {
      count += mjson_printf(fn, fndata, ",\n");
    }

    const dd_telemetry_metric *metric = metrics[i];
    combined_tags_t combined_tags = {.tags = metric->tags, .base_tags = ctx.client->base_tags};

    count += mjson_printf(
        fn, fndata,
        "            {\n"
        "                \"metric\": %Q,\n"
        "                \"tags\": %M,\n"
        "                \"points\": %M,\n"
        "                \"type\": %Q,\n"
        "                \"common\": %B\n"
        "            }",
        metric->name, mjson_tags_printer, combined_tags, mjson_points_printer, metric->points,
        metric->type == METRIC_TYPE_COUNTER ? "count" : "distribution", metric->common
    );
  }
  count += mjson_printf(fn, fndata, "\n        ]");

  return count;
}

bool telemetry_client_send(telemetry_client_t *client, dd_telemetry_metric metric) {
  dd_telemetry_metric *metrics[] = {&metric, NULL};
  return telemetry_client_send_multi(client, metrics);
}

bool telemetry_client_send_multi(telemetry_client_t *client, dd_telemetry_metric *metrics[]) {
  const char *lang_name = language_detected() ? language_name() : "unknown";
  const char *lang_version = language_detected() ? language_version() : "unknown";

  char content[TELEMETRY_BODY_BUF_SIZE];
  int content_len = mjson_snprintf(
      content, sizeof(content),
      "{\n"
      "    \"api_version\": \"" API_VERSION
      "\",\n"
      "    \"request_type\": \"generate-metrics\",\n"
      "    \"seq_id\": 1,\n"
      "    \"runtime_id\": %Q,\n"
      "    \"tracer_time\": %ld,\n"
      "    \"payload\": {\n"
      "        \"namespace\": \"tracers\",\n"
      "        \"series\": %M\n"
      "    },\n"
      "    \"application\": {\n"
      "        \"service_name\": \"unknown\",\n"
      "        \"tracer_version\": \"unknown\",\n"
      "        \"language_name\": %Q,\n"
      "        \"language_version\": %Q\n"
      "    },\n"
      "    \"host\": {\n"
      "        \"hostname\": %Q,\n"
      "        \"architecture\": %Q,\n"
      "        \"kernel_name\": %Q,\n"
      "        \"kernel_release\": %Q,\n"
      "        \"kernel_version\": %Q,\n"
      "        \"os\": %Q,\n"
      "        \"os_version\": %Q\n"
      "    }\n"
      "}\n",
      get_runtime_id(), time(NULL), mjson_metrics_printer, MJSON_CTX(client, metrics), lang_name,
      lang_version, platform_hostname(), platform_architecture(), platform_kernel_name(),
      platform_kernel_release(), platform_kernel_version(), platform_os_name(),
      platform_os_version()
  );

  dd_http_client_request request = {
      .path = "/telemetry/proxy/api/" API_VERSION "/apmtelemetry",
      .content = content,
      .conten_len = content_len,
      .method = "POST",
      .headers = NULL,
  };

  if (!http_client_headers_add(&request, json_content_type_header)) {
    return false;
  }

  if (!http_client_headers_add(&request, generate_metrics_request_type_header)) {
    return false;
  }

  if (client->dd_entity_id) {
    dd_http_client_header header = {
        .key = ENTITY_ID_HEADER,
        .value = client->dd_entity_id,
    };
    if (!http_client_headers_add(&request, header)) {
      return false;
    }
  }

  if (client->dd_external_env) {
    dd_http_client_header header = {
        .key = EXTERNAL_ENV_HEADER,
        .value = client->dd_external_env,
    };
    if (!http_client_headers_add(&request, header)) {
      return false;
    }
  }

  dd_http_client_response response = {0};

  result res = http_client_send(client->http_client, &request, &response);
  http_client_headers_release(&request);

  if (is_error(res)) {
    DD_LOG_WARNING("unable to send the HTTP telemetry request: %s", res.msg);
    return false;
  }

  if (response.status_code < 200 || response.status_code >= 300) {
    DD_LOG_WARNING("invalid status code received: %d", response.status_code);
    return false;
  }

  return true;
}
