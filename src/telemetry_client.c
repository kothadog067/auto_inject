#define _GNU_SOURCE
#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <time.h>

#include <flatcc/flatcc_builder.h>
#include "telemetry_builder.h"

#include <dd/configuration.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/platform.h>
#include <dd/runtime_id.h>
#include <dd/socket_client.h>
#include <dd/strings.h>
#include <dd/telemetry_client.h>

#define EXTERNAL_ENV_ENV_VAR "DD_EXTERNAL_ENV"

// Namespace macro for flatcc generated code (namespace dd.inject.telemetry)
#define telem_ns(x) FLATBUFFERS_WRAP_NAMESPACE(dd_inject_telemetry, x)

bool telemetry_client_initialize(telemetry_client_t *client) {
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

/**
 * @brief Build and send a single metric as a flatbuffer datagram.
 */
static bool send_metric_flatbuffer(
    telemetry_client_t *client,
    const dd_telemetry_client_metric *metric
) {
  const char *lang_name = !str_empty(language_name()) ? language_name() : "unknown";
  const char *lang_version = !str_empty(language_version()) ? language_version() : "unknown";
  const char *sdk_version =
      !str_empty(language_sdk_version()) ? language_sdk_version() : "unknown";
  const char *external_env = getenv(EXTERNAL_ENV_ENV_VAR);

  // Use the first point's value (current behavior: metrics always have exactly one point)
  double value = 0.0;
  if (metric->points && metric->points[0]) {
    value = metric->points[0]->value;
  }

  flatcc_builder_t builder;
  flatcc_builder_init(&builder);

  telem_ns(TelemetryMetric_start_as_root(&builder));
  telem_ns(TelemetryMetric_name_create_str(&builder, metric->name));
  telem_ns(TelemetryMetric_type_add(
      &builder,
      metric->type == METRIC_TYPE_COUNTER ? telem_ns(MetricType_Counter)
                                          : telem_ns(MetricType_Distribution)
  ));
  telem_ns(TelemetryMetric_value_add(&builder, value));

  // Build tags vector: base_tags + metric tags
  telem_ns(TelemetryMetric_tags_start(&builder));
  if (client->base_tags) {
    for (int i = 0; client->base_tags[i] != NULL; i++) {
      telem_ns(TelemetryMetric_tags_push_create_str(&builder, client->base_tags[i]));
    }
  }
  if (metric->tags) {
    for (int i = 0; metric->tags[i] != NULL; i++) {
      telem_ns(TelemetryMetric_tags_push_create_str(&builder, metric->tags[i]));
    }
  }
  telem_ns(TelemetryMetric_tags_end(&builder));

  telem_ns(TelemetryMetric_runtime_id_create_str(&builder, get_runtime_id()));
  telem_ns(TelemetryMetric_language_name_create_str(&builder, lang_name));
  telem_ns(TelemetryMetric_language_version_create_str(&builder, lang_version));
  telem_ns(TelemetryMetric_injector_version_create_str(&builder, sdk_version));

  if (external_env) {
    telem_ns(TelemetryMetric_external_env_create_str(&builder, external_env));
  }

  telem_ns(TelemetryMetric_end_as_root(&builder));

  size_t size = 0;
  void *buf = flatcc_builder_finalize_buffer(&builder, &size);
  if (!buf) {
    DD_LOG_WARNING("failed to finalize telemetry flatbuffer");
    flatcc_builder_clear(&builder);
    return false;
  }

  bool ok = socket_client_send(buf, size);
  free(buf);
  flatcc_builder_clear(&builder);

  if (!ok) {
    DD_LOG_DEBUG("failed to send telemetry metric '%s'", metric->name);
  }

  return ok;
}

bool telemetry_client_send_metric(telemetry_client_t *client, dd_telemetry_client_metric metric) {
  return send_metric_flatbuffer(client, &metric);
}

bool telemetry_client_send_metric_multi(
    telemetry_client_t *client,
    dd_telemetry_client_metric *metrics[]
) {
  if (!metrics) {
    return false;
  }

  bool all_ok = true;
  for (int i = 0; metrics[i] != NULL; i++) {
    if (!send_metric_flatbuffer(client, metrics[i])) {
      all_ok = false;
    }
  }

  return all_ok;
}

void telemetry_client_release(telemetry_client_t *client) {
  (void)client;
  // No resources to release for the socket-based client.
  // The socket is opened and closed per-send in socket_client_send().
}
