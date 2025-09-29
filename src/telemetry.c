#define _GNU_SOURCE

#include <dd/configuration.h>
#include <dd/crashtracker.h>
#include <dd/log.h>
#include <dd/telemetry.h>

typedef enum {
  TELEMETRY_STATUS_UNINITIALIZED,
  TELEMETRY_STATUS_DISABLED,
  TELEMETRY_STATUS_OK,
  TELEMETRY_STATUS_ERROR,
} telemetry_status_t;

telemetry_client_t global_client = {0};
telemetry_status_t global_client_status = TELEMETRY_STATUS_UNINITIALIZED;

static bool initialize_global_client() {
  // Don't try to send telemetry again if an issue was encountered previously, or if telemetry is
  // disabled
  if (global_client_status == TELEMETRY_STATUS_ERROR ||
      global_client_status == TELEMETRY_STATUS_DISABLED) {
    return false;
  }

  if (!config_telemetry_is_enabled()) {
    global_client_status = TELEMETRY_STATUS_DISABLED;
    DD_LOG_INFO("telemetry is disabled by environment variable DD_INSTRUMENTATION_TELEMETRY_ENABLED"
    );
    return false;
  }

  if (global_client_status == TELEMETRY_STATUS_UNINITIALIZED) {
    if (!telemetry_client_initialize(&global_client)) {
      global_client_status = TELEMETRY_STATUS_ERROR;
      return false;
    }
    global_client_status = TELEMETRY_STATUS_OK;
  }

  return true;
}

void telemetry_send_metric(dd_telemetry_client_metric metric) {
  if (!initialize_global_client()) {
    return;
  }

  if (!telemetry_client_send_metric(&global_client, metric)) {
    global_client_status = TELEMETRY_STATUS_ERROR;
    DD_LOG_WARNING("unable to increment the telemetry metric '%s'", metric.name);
  }
}

void telemetry_send_log(dd_telemetry_client_log log) {
  if (!initialize_global_client()) {
    return;
  }

  if (!telemetry_client_send_log(&global_client, log)) {
    global_client_status = TELEMETRY_STATUS_ERROR;
    DD_LOG_WARNING("unable to send the telemetry log '%s'", log.message);
  }
}

void telemetry_release() {
  DD_STAGE(TELEMETRY_RELEASE);

  telemetry_client_release(&global_client);
  global_client_status = TELEMETRY_STATUS_UNINITIALIZED;
}
