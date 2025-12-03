extern "C" {
    #include <stdlib.h>
    #include <stdbool.h>
    #include <stdio.h>
    #include <time.h>
    #include <mjson.h>
    int atoi(const char* str);
    char* getenv(const char* name);
    long strtol(const char* str, char** endptr, int base);
    
    #include <dd/languages.h>
    #include <dd/log.h>
    #include <dd/os_compat.h>
    #include <dd/platform.h>
    #include <dd/runtime_id.h>
    #include <dd/strings.h>
    #include <dd/telemetry_client.h>    
}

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
#define TELEMETRY_BODY_BUF_SIZE 2048

#define API_VERSION "v2"

#define STRINGIFY(x) #x
#define TOSTRING(x) STRINGIFY(x)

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

#ifndef _WIN32
  if (access(TRACE_AGENT_UNIX_DOMAIN_SOCKET_PATH, F_OK) == 0) {
    return strncpy_safer(url_buf, "unix://" TRACE_AGENT_UNIX_DOMAIN_SOCKET_PATH, url_buf_size);
  }
#endif

  return strncpy_safer(
      url_buf, "http://" AGENT_DEFAULT_HOST ":" TOSTRING(TRACE_AGENT_DEFAULT_PORT), url_buf_size
  );
}

static dd_http_client *initialize_http_client() {
  char url_buf[TELEMETRY_URL_BUF_SIZE];
  if (!get_agent_url(url_buf, sizeof(url_buf))) {
    DD_LOG_WARNING("failed to get agent URL, the URL buffer is too small");
    return nullptr;
  }

  DD_LOG_DEBUG("using agent URL: %s", url_buf);

  dd_http_client *http_client =
      http_client_new(url_buf, TELEMETRY_CLIENT_CONNECT_TIMEOUT_MS, TELEMETRY_CLIENT_TIMEOUT_MS);
  if (!http_client) {
    DD_LOG_WARNING("failed to create HTTP client");
    return nullptr;
  }

  return http_client;
}

static dd_http_client_header json_content_type_header = {
    .value = "application/json",
    .key = "Content-Type",
};

static dd_http_client_header generate_metrics_request_type_header = {
    .value = "generate-metrics",
    .key = "DD-Telemetry-Request-Type",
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
  combined_tags_t *tags = va_arg(*ap, combined_tags_t *);

  int tag_count = 0;
  int count = 0;
  count += mjson_printf(fn, fndata, "[");
  if (tags->base_tags) {
    for (int i = 0; tags->base_tags[i] != nullptr; i++) {
      const char *fmt = (tag_count++) ? ",%Q" : "%Q";
      count += mjson_printf(fn, fndata, fmt, tags->base_tags[i]);
    }
  }
  if (tags->tags) {
    for (int i = 0; tags->tags[i] != nullptr; i++) {
      const char *fmt = (tag_count++) ? ",%Q" : "%Q";
      count += mjson_printf(fn, fndata, fmt, tags->tags[i]);
    }
  }
  count += mjson_printf(fn, fndata, "]");

  return count;
}

// Custom printer for timestamps to handle 64-bit time_t on all platforms
static int mjson_timestamp_printer(mjson_print_fn_t fn, void *fndata, va_list *ap) {
  time_t timestamp = va_arg(*ap, time_t);
  char buf[32];
  snprintf(buf, sizeof(buf), "%lld", (long long)timestamp);
  return fn(buf, (int)strlen(buf), fndata);
}

static int mjson_points_printer(mjson_print_fn_t fn, void *fndata, va_list *ap) {
  const dd_telemetry_client_metric_point **points =
      va_arg(*ap, const dd_telemetry_client_metric_point **);
  if (!points) {
    return mjson_printf(fn, fndata, "[]");
  }

  int count = 0;
  count += mjson_printf(fn, fndata, "[");
  for (int i = 0; points[i] != nullptr; i++) {
    const char *fmt = i ? ",[%M, %.*g]" : "[%M, %.*g]";
    count += mjson_printf(
        fn, fndata, fmt, mjson_timestamp_printer, points[i]->timestamp, 6 /* precision */,
        points[i]->value
    );
  }
  count += mjson_printf(fn, fndata, "]");

  return count;
}

static int mjson_metrics_printer(mjson_print_fn_t fn, void *fndata, va_list *ap) {
  mjson_ctx_t *ctx = va_arg(*ap, mjson_ctx_t *);
  const dd_telemetry_client_metric **metrics = (const dd_telemetry_client_metric **)ctx->payload;

  if (!metrics) {
    return mjson_printf(fn, fndata, "[]");
  }

  int count = 0;
  count += mjson_printf(fn, fndata, "[\n");
  for (int i = 0; metrics[i] != nullptr; i++) {
    if (i) {
      count += mjson_printf(fn, fndata, ",\n");
    }

    const dd_telemetry_client_metric *metric = metrics[i];
    combined_tags_t combined_tags = {.tags = metric->tags, .base_tags = ctx->client->base_tags};

    count += mjson_printf(
        fn, fndata,
R"(            {
                "metric": %Q,
                "tags": %M,
                "points": %M,
                "type": %Q,
                "common": %B
            })",
        metric->name, mjson_tags_printer, &combined_tags, mjson_points_printer, metric->points,
        metric->type == METRIC_TYPE_COUNTER ? "count" : "distribution", metric->common
    );
  }
  count += mjson_printf(fn, fndata, "\n        ]");

  return count;
}

bool telemetry_client_send_metric(telemetry_client_t *client, dd_telemetry_client_metric metric) {
  dd_telemetry_client_metric *metrics[] = {&metric, nullptr};
  return telemetry_client_send_metric_multi(client, metrics);
}

bool telemetry_client_send_metric_multi(
    telemetry_client_t *client,
    dd_telemetry_client_metric *metrics[]
) {
  const char *lang_name = "unknown";
  const char *lang_version = "unknown";
  const char *sdk_version = "unknown";

  if (language_detected()) {
    lang_name = language_name();
    lang_version = language_version();
    sdk_version = language_sdk_version();
  }

  char content[TELEMETRY_BODY_BUF_SIZE];
  time_t current_time = time(nullptr);
  mjson_ctx_t ctx = {.client = client, .payload = metrics};
  int content_len = mjson_snprintf(
      content, sizeof(content),
      R"({
    "api_version": ")" API_VERSION R"(",
    "request_type": "generate-metrics",
    "seq_id": 1,
    "runtime_id": %Q,
    "tracer_time": %M,
    "payload": {
        "namespace": "tracers",
        "series": %M
    },
    "application": {
        "service_name": "unknown",
        "tracer_version": %Q,
        "language_name": %Q,
        "language_version": %Q
    },
    "host": {
        "hostname": %Q,
        "architecture": %Q,
        "kernel_name": %Q,
        "kernel_release": %Q,
        "kernel_version": %Q,
        "os": %Q,
        "os_version": %Q
    }
}
)",
      get_runtime_id(), mjson_timestamp_printer, current_time, mjson_metrics_printer,
      &ctx, sdk_version, lang_name, lang_version, platform_hostname(),
      platform_architecture_str(), platform_kernel_name(), platform_kernel_release(),
      platform_kernel_version(), platform_os_name(), platform_os_version()
  );

  dd_http_client_request request = {
      .path = "/telemetry/proxy/api/" API_VERSION "/apmtelemetry",
      .method = "POST",
      .content = content,
      .conten_len = content_len,
      .headers = nullptr,
  };

  if (!http_client_headers_add(&request, json_content_type_header)) {
    goto error_cleanup;
  }

  if (!http_client_headers_add(&request, generate_metrics_request_type_header)) {
    goto error_cleanup;
  }

  {
    const char *dd_external_env = getenv(EXTERNAL_ENV_ENV_VAR);
    if (dd_external_env) {
      dd_http_client_header header = {
          .value = dd_external_env,
          .key = EXTERNAL_ENV_HEADER,
      };
      if (!http_client_headers_add(&request, header)) {
        goto error_cleanup;
      }
    }
  }

  // Send response
  {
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
  }

error_cleanup:
  http_client_request_release(&request);
  return false;
}

void telemetry_client_release(telemetry_client_t *client) {
  if (client->http_client) {
    http_client_release(client->http_client);
    client->http_client = nullptr;
  }
}
