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
#include <dd/telemetry_injection_metadata.h>
#include <dd/version.h>

#define API_VERSION "v1"
#define TELEMETRY_BODY_BUF_SIZE 4096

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

static const char *injection_result_str(dd_injection_result r) {
  switch (r) {
    case INJECTION_RESULT_SUCCESS:
      return "success";
    case INJECTION_RESULT_ABORT:
      return "abort";
    case INJECTION_RESULT_ERROR:
      return "error";
    case INJECTION_RESULT_DISCOVERY:
      return "discovery";
    case INJECTION_RESULT_UNKNOWN:
      return "unknown";
  }
  return "unknown";
}

static const char *injection_result_class_str(dd_injection_result_class c) {
  switch (c) {
    case INJECTION_RESULT_CLASS_SUCCESS:
      return "success";
    case INJECTION_RESULT_CLASS_INCOMPATIBLE_RUNTIME:
      return "incompatible_runtime";
    case INJECTION_RESULT_CLASS_ALREADY_INSTRUMENTED:
      return "already_instrumented";
    case INJECTION_RESULT_CLASS_INCORRECT_INSTALLATION:
      return "incorrect_installation";
    case INJECTION_RESULT_CLASS_LANGUAGE_UNKNOWN:
      return "language_unknown";
    case INJECTION_RESULT_CLASS_INTERNAL_ERROR:
      return "internal_error";
    case INJECTION_RESULT_CLASS_CRASH:
      return "crash";
    case INJECTION_RESULT_CLASS_DISCOVERY:
      return "discovery";
    case INJECTION_RESULT_CLASS_DISABLED:
      return "disabled";
    case INJECTION_RESULT_CLASS_WORKLOAD_SELECTION:
      return "Instrumentation Rules";
    case INJECTION_RESULT_CLASS_UNKNOWN:
      return "unknown";
  }
  return "unknown";
}

int telemetry_injection_metadata_get_json(
    char *buf,
    size_t size,
    telemetry_client_t *client,
    dd_injection_metadata metadata
) {
  (void)client;

  const char *lang_name = str_empty(language_name()) ? "unknown" : language_name();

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
      "\"request_type\":\"injection-metadata\","
      "\"seq_id\":1,"
      "\"runtime_id\":\"%s\","
      "\"tracer_time\":%lld,"
      "\"payload\":{"
      "\"runtime_id\":\"%s\","
      "\"component\":\"%s\","
      "\"component_version\":\"%s\","
      "\"injector_version\":\"" INJECT_VERSION
      "\","
      "\"result\":\"%s\","
      "\"result_reason\":\"%s\","
      "\"result_class\":\"%s\","
      "\"command_line\":\"%s\","
      "\"timestamp_millis\":%lld,"
      "\"create_time_millis\":%lld,"
      "\"language\":\"%s\""
      "},"
      "\"application\":{"
      "\"service_name\":\"unknown\","
      "\"env\":\"\","
      "\"tracer_version\":\"" INJECT_VERSION
      "\","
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
      get_runtime_id(), (long long)current_time, get_runtime_id(),
      metadata.component ? metadata.component : "",
      metadata.component_version ? metadata.component_version : "",
      injection_result_str(metadata.result), metadata.result_reason ? metadata.result_reason : "",
      injection_result_class_str(metadata.result_class),
      metadata.command_line ? metadata.command_line : "", metadata.timestamp_millis,
      metadata.create_time_millis, metadata.language ? metadata.language : "", lang_name,
      lang_version, platform_hostname(), platform_architecture_str(), platform_kernel_name(),
      platform_kernel_release(), platform_kernel_version(), platform_os_name(),
      platform_os_version()
  );

  return pos;
}

bool telemetry_injection_metadata_send(telemetry_client_t *client, dd_injection_metadata metadata) {
  char buf[TELEMETRY_BODY_BUF_SIZE];
  int len = telemetry_injection_metadata_get_json(buf, sizeof(buf), client, metadata);
  DD_LOG_DEBUG("injection-metadata JSON: %.*s", len, buf);

  dd_http_client_header headers[4];
  int header_count = 0;
  headers[header_count++] =
      (dd_http_client_header){.key = "Content-Type", .value = "application/json"};
  headers[header_count++] =
      (dd_http_client_header){.key = "DD-Telemetry-API-Version", .value = "v1"};
  headers[header_count++] =
      (dd_http_client_header){.key = "DD-Telemetry-Request-Type", .value = "injection-metadata"};

  const char *ext_env = getenv(EXTERNAL_ENV_ENV_VAR);
  if (ext_env) {
    headers[header_count++] =
        (dd_http_client_header){.key = "Datadog-External-Env", .value = ext_env};
  }

  return telemetry_client_send(
      client, "/telemetry/proxy/api/v2/apmtelemetry", buf, len, headers, header_count
  );
}
