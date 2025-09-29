#define _GNU_SOURCE
#include <stdbool.h>
#include <stdio.h>
#include <sys/time.h>
#include <time.h>
#include <unistd.h>

#include <mjson.h>

#include <dd/languages.h>
#include <dd/log.h>
#include <dd/platform.h>
#include <dd/runtime_id.h>
#include <dd/strings.h>
#include <dd/telemetry_client.h>

#define AGENT_DEFAULT_HOST "localhost"
#define TRACE_AGENT_DEFAULT_PORT 8126
#define TRACE_AGENT_UNIX_DOMAIN_SOCKET_PATH "/var/run/datadog/apm.socket"

#define AGENT_HOST_ENV_VAR "DD_AGENT_HOST"
#define TRACE_AGENT_URL_ENV_VAR "DD_TRACE_AGENT_URL"
#define TRACE_AGENT_PORT_ENV_VAR "DD_TRACE_AGENT_PORT"

#define EXTERNAL_ENV_ENV_VAR "DD_EXTERNAL_ENV"
#define EXTERNAL_ENV_HEADER "Datadog-External-Env"

#define TELEMETRY_CLIENT_CONNECT_TIMEOUT_MS 1000
#define TELEMETRY_CLIENT_TIMEOUT_MS 1000

#define TELEMETRY_URL_BUF_SIZE 1024
#define TELEMETRY_TAGS_BUF_SIZE 1024
#define TELEMETRY_BODY_BUF_SIZE 4096
#define TELEMETRY_PAYLOAD_BUF_SIZE 2048

#define API_VERSION "v2"

#define STRINGIFY(x) #x
#define TOSTRING(x) STRINGIFY(x)

#define MJSON_CTX(_client, _payload)                                                               \
  (mjson_ctx_t) {                                                                                  \
    .client = (_client), .payload = (_payload)                                                     \
  }

typedef struct {
  const char **tags;
  const char **base_tags;
} combined_tags_t;

typedef struct {
  telemetry_client_t *client;
  void *payload;
} mjson_ctx_t;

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

static dd_http_client_header logs_request_type_header = {
    .key = "DD-Telemetry-Request-Type",
    .value = "logs",
};

bool telemetry_client_initialize(telemetry_client_t *client) {
  dd_http_client *http_client = initialize_http_client();
  if (!http_client) {
    DD_LOG_WARNING("failed to initialize telemetry HTTP client");
    return false;
  }

  client->http_client = http_client;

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

  return true;
}

static int mjson_tags_printer(mjson_print_fn_t fn, void *fndata, va_list *ap) {
  combined_tags_t tags = va_arg(*ap, combined_tags_t);

  int tag_count = 0;
  int count = 0;
  count += mjson_printf(fn, fndata, "[");
  for (int i = 0; tags.base_tags && tags.base_tags[i] != NULL; i++) {
    const char *fmt = (tag_count++) ? ",%Q" : "%Q";
    count += mjson_printf(fn, fndata, fmt, tags.base_tags[i]);
  }
  for (int i = 0; tags.tags && tags.tags[i] != NULL; i++) {
    const char *fmt = (tag_count++) ? ",%Q" : "%Q";
    count += mjson_printf(fn, fndata, fmt, tags.tags[i]);
  }
  count += mjson_printf(fn, fndata, "]");

  return count;
}

static bool
append_str_array_to_buffer(char *buf, size_t buf_size, size_t *offset, const char **array) {
  if (!array) {
    return true;
  }

  for (int i = 0; array[i] != NULL; i++) {
    const char *fmt = (*offset > 0) ? "," : "";
    size_t remaining = buf_size - *offset;

    size_t len = strlen(fmt) + strlen(array[i]);
    if (len > remaining) {
      return false;
    }
    int written = snprintf(buf + *offset, remaining, "%s%s", fmt, array[i]);
    if (written < 0 || (size_t)written >= remaining) {
      return false;
    }
    *offset += (size_t)written;
  }

  return true;
}

static int mjson_tags_inlined_printer(mjson_print_fn_t fn, void *fndata, va_list *ap) {
  combined_tags_t tags = va_arg(*ap, combined_tags_t);

  char tags_buf[TELEMETRY_TAGS_BUF_SIZE] = {0};
  size_t offset = 0;

  if (!append_str_array_to_buffer(tags_buf, TELEMETRY_TAGS_BUF_SIZE - 1, &offset, tags.base_tags) ||
      !append_str_array_to_buffer(tags_buf, TELEMETRY_TAGS_BUF_SIZE - 1, &offset, tags.tags)) {
    DD_LOG_WARNING("telemetry tags buffer overflow, truncating tags");
  }

  return mjson_printf(fn, fndata, "%Q", tags_buf);
}

static int mjson_points_printer(mjson_print_fn_t fn, void *fndata, va_list *ap) {
  const dd_telemetry_client_metric_point **points =
      va_arg(*ap, const dd_telemetry_client_metric_point **);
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

static int mjson_metrics_printer(mjson_print_fn_t fn, void *fndata, va_list *ap) {
  mjson_ctx_t ctx = va_arg(*ap, mjson_ctx_t);
  const dd_telemetry_client_metric **metrics = (const dd_telemetry_client_metric **)ctx.payload;

  if (!metrics) {
    return mjson_printf(fn, fndata, "[]");
  }

  int count = 0;
  count += mjson_printf(fn, fndata, "[\n");
  for (int i = 0; metrics[i] != NULL; i++) {
    if (i) {
      count += mjson_printf(fn, fndata, ",\n");
    }

    const dd_telemetry_client_metric *metric = metrics[i];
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

static int mjson_logs_printer(mjson_print_fn_t fn, void *fndata, va_list *ap) {
  mjson_ctx_t ctx = va_arg(*ap, mjson_ctx_t);
  const dd_telemetry_client_log **logs = (const dd_telemetry_client_log **)ctx.payload;

  if (!logs) {
    return mjson_printf(fn, fndata, "[]");
  }

  int count = 0;
  count += mjson_printf(fn, fndata, "[\n");
  for (int i = 0; logs[i] != NULL; i++) {
    if (i) {
      count += mjson_printf(fn, fndata, ",\n");
    }

    const dd_telemetry_client_log *log = logs[i];
    combined_tags_t combined_tags = {.tags = log->tags, .base_tags = ctx.client->base_tags};

    count += mjson_printf(
        fn, fndata,
        "            {\n"
        "                \"message\": %Q,\n"
        "                \"level\": %Q,\n"
        "                \"count\": %d,\n"
        "                \"stack_trace\": %Q,\n"
        "                \"tags\": %M,\n"
        "                \"is_sensitive\": %B,\n"
        "                \"is_crash\": %B\n"
        "            }",
        log->message, log->level, log->count, log->stack_trace, mjson_tags_inlined_printer,
        combined_tags, log->is_sensitive, log->is_crash
    );
  }
  count += mjson_printf(fn, fndata, "\n        ]");

  return count;
}

static bool send_request(
    telemetry_client_t *client,
    const char *request_type,
    const char *payload,
    dd_http_client_header request_type_header
) {
  const char *lang_name = "unknown";
  const char *lang_version = "unknown";
  const char *sdk_version = "unknown";

  if (language_detected()) {
    lang_name = language_name();
    lang_version = language_version();
    sdk_version = language_sdk_version();
  }

  char content[TELEMETRY_BODY_BUF_SIZE] = {0};
  int content_len = mjson_snprintf(
      content, sizeof(content),
      "{\n"
      "    \"api_version\": \"" API_VERSION
      "\",\n"
      "    \"request_type\": %Q,\n"
      "    \"seq_id\": 1,\n"
      "    \"runtime_id\": %Q,\n"
      "    \"tracer_time\": %ld,\n"
      "    \"payload\": %s,\n"
      "    \"application\": {\n"
      "        \"service_name\": \"unknown\",\n"
      "        \"tracer_version\": %Q,\n"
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
      request_type, get_runtime_id(), time(NULL), payload, sdk_version, lang_name, lang_version,
      platform_hostname(), platform_architecture_str(), platform_kernel_name(),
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
    goto error_cleanup;
  }

  if (!http_client_headers_add(&request, request_type_header)) {
    goto error_cleanup;
  }

  const char *dd_external_env = getenv(EXTERNAL_ENV_ENV_VAR);
  if (dd_external_env) {
    dd_http_client_header header = {
        .key = EXTERNAL_ENV_HEADER,
        .value = dd_external_env,
    };
    if (!http_client_headers_add(&request, header)) {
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

bool telemetry_client_send_metric(telemetry_client_t *client, dd_telemetry_client_metric metric) {
  dd_telemetry_client_metric *metrics[] = {&metric, NULL};
  return telemetry_client_send_metric_multi(client, metrics);
}

bool telemetry_client_send_metric_multi(
    telemetry_client_t *client,
    dd_telemetry_client_metric *metrics[]
) {
  char payload[TELEMETRY_PAYLOAD_BUF_SIZE] = {0};
  mjson_snprintf(
      payload, sizeof(payload),
      "{\n"
      "        \"namespace\": \"tracers\",\n"
      "        \"series\": %M\n"
      "    }",
      mjson_metrics_printer, MJSON_CTX(client, metrics)
  );

  return send_request(client, "generate-metrics", payload, generate_metrics_request_type_header);
}

bool telemetry_client_send_log(telemetry_client_t *client, dd_telemetry_client_log log) {
  dd_telemetry_client_log *logs[] = {&log, NULL};
  return telemetry_client_send_log_multi(client, logs);
}

bool telemetry_client_send_log_multi(telemetry_client_t *client, dd_telemetry_client_log *logs[]) {
  char payload[TELEMETRY_PAYLOAD_BUF_SIZE] = {0};
  mjson_snprintf(
      payload, sizeof(payload),
      "{\n"
      "        \"logs\": %M\n"
      "    }",
      mjson_logs_printer, MJSON_CTX(client, logs)
  );

  return send_request(client, "logs", payload, logs_request_type_header);
}

void telemetry_client_release(telemetry_client_t *client) {
  if (client->http_client) {
    http_client_release(client->http_client);
    client->http_client = NULL;
  }
}
