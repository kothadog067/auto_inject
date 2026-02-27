#define _GNU_SOURCE
#include <stdarg.h>
#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <time.h>

#include <dd/languages.h>
#include <dd/log.h>
#include <dd/platform.h>
#include <dd/runtime_id.h>
#include <dd/strings.h>
#include <dd/telemetry_metric.h>
#include <dd/version.h>

#define API_VERSION "v2"
#define TELEMETRY_BODY_BUF_SIZE 2048

#define EXTERNAL_ENV_ENV_VAR "DD_EXTERNAL_ENV"

#ifndef _MSC_VER
__attribute__((format(printf, 4, 5)))
#endif
static int
buf_append(char *buf, size_t buf_size, int pos, const char *fmt, ...) {
  if (pos < 0 || (size_t)pos >= buf_size) {
    return pos;
  }
  va_list ap;
  va_start(ap, fmt);
  int n = vsnprintf(buf + pos, buf_size - (size_t)pos, fmt, ap);
  va_end(ap);
  if (n < 0) {
    return -1;
  }
  return pos + n;
}

static void format_tags(char *buf, size_t size, const char *base, const char **extra) {
  int pos = buf_append(buf, size, 0, "%s", base);
  if (extra) {
    for (int i = 0; extra[i]; i++) {
      pos = buf_append(buf, size, pos, ",\"%s\"", extra[i]);
    }
  }
}

static int format_metrics_json(
    char *buf,
    size_t size,
    telemetry_client_t *client,
    dd_telemetry_client_metric *metrics[]
) {
  const char *lang_name = str_empty(language_name()) ? "unknown" : language_name();
  const char *sdk_version = str_empty(language_sdk_version()) ? "unknown" : language_sdk_version();

  char lang_version_str[VERSION_STRING_MAX] = {0};
  const char *lang_version = "unknown";
  if (semver_to_string(lang_version_str, sizeof(lang_version_str), language_version_semver())) {
    lang_version = lang_version_str;
  }

  time_t current_time = time(NULL);
  int pos = 0;

  pos = buf_append(
      buf, size, pos,
      "{"
      "\"api_version\":\"" API_VERSION
      "\","
      "\"request_type\":\"generate-metrics\","
      "\"seq_id\":1,"
      "\"runtime_id\":\"%s\","
      "\"tracer_time\":%lld,"
      "\"payload\":{"
      "\"namespace\":\"tracers\","
      "\"series\":[",
      get_runtime_id(), (long long)current_time
  );

  if (metrics) {
    for (int i = 0; metrics[i] != NULL; i++) {
      if (i > 0) {
        pos = buf_append(buf, size, pos, ",");
      }

      const dd_telemetry_client_metric *m = metrics[i];

      char tags[256];
      format_tags(tags, sizeof(tags), client->base_tags_json, m->tags);

      pos = buf_append(
          buf, size, pos,
          "{"
          "\"metric\":\"%s\","
          "\"tags\":[%s],"
          "\"points\":[",
          m->name ? m->name : "", tags
      );

      if (m->points) {
        for (int j = 0; m->points[j] != NULL; j++) {
          pos = buf_append(
              buf, size, pos, j ? ",[%lld,%.*g]" : "[%lld,%.*g]",
              (long long)m->points[j]->timestamp, 6, m->points[j]->value
          );
        }
      }

      pos = buf_append(
          buf, size, pos,
          "],"
          "\"type\":\"%s\","
          "\"common\":%s"
          "}",
          m->type == METRIC_TYPE_COUNTER ? "count" : "distribution", m->common ? "true" : "false"
      );
    }
  }

  pos = buf_append(
      buf, size, pos,
      "]},"
      "\"application\":{"
      "\"service_name\":\"unknown\","
      "\"tracer_version\":\"%s\","
      "\"language_name\":\"%s\","
      "\"language_version\":\"%s\""
      "},"
      "\"host\":{"
      "\"hostname\":\"%s\","
      "\"architecture\":\"%s\","
      "\"kernel_name\":\"%s\","
      "\"kernel_release\":\"%s\","
      "\"kernel_version\":\"%s\","
      "\"os\":\"%s\","
      "\"os_version\":\"%s\""
      "}"
      "}",
      sdk_version, lang_name, lang_version, platform_hostname(), platform_architecture_str(),
      platform_kernel_name(), platform_kernel_release(), platform_kernel_version(),
      platform_os_name(), platform_os_version()
  );

  return pos;
}

int telemetry_metric_get_json(
    char *buf,
    size_t size,
    telemetry_client_t *client,
    dd_telemetry_client_metric metric
) {
  dd_telemetry_client_metric *metrics[] = {&metric, NULL};
  return format_metrics_json(buf, size, client, metrics);
}

bool telemetry_metric_send_raw(telemetry_client_t *client, const char *content, int content_len) {
  dd_http_client_header headers[3];
  int header_count = 0;
  headers[header_count++] =
      (dd_http_client_header){.key = "Content-Type", .value = "application/json"};
  headers[header_count++] =
      (dd_http_client_header){.key = "DD-Telemetry-Request-Type", .value = "generate-metrics"};

  const char *ext_env = getenv(EXTERNAL_ENV_ENV_VAR);
  if (ext_env) {
    headers[header_count++] =
        (dd_http_client_header){.key = "Datadog-External-Env", .value = ext_env};
  }

  return telemetry_client_send(
      client, "/telemetry/proxy/api/v2/apmtelemetry", content, content_len, headers, header_count
  );
}

bool telemetry_metric_send(telemetry_client_t *client, dd_telemetry_client_metric metric) {
  dd_telemetry_client_metric *metrics[] = {&metric, NULL};
  return telemetry_metric_send_multi(client, metrics);
}

bool telemetry_metric_send_multi(
    telemetry_client_t *client,
    dd_telemetry_client_metric *metrics[]
) {
  char buf[TELEMETRY_BODY_BUF_SIZE];
  int len = format_metrics_json(buf, sizeof(buf), client, metrics);
  return telemetry_metric_send_raw(client, buf, len);
}
