#include <stdlib.h>
#include <string.h>
#include <windows.h>

#include <dd/configuration.h>
#include <dd/log.h>
#include <dd/runtime_id.h>
#include <dd/telemetry.h>
#include <dd/telemetry_injection_metadata.h>

typedef bool (*telemetry_send_fn)(telemetry_client_t *client, const char *content, int content_len);

typedef struct {
  char *content;
  int content_len;
  telemetry_send_fn send;
} telemetry_payload_t;

/**
 * @brief Thread procedure that sends telemetry data.
 *
 * @details
 * This function is executed in a separate thread to avoid blocking DllMain, as opening a socket
 * in DllMain can cause deadlocks and loader lock issues.
 * As per Microsoft's guidelines, creating threads is discouraged in DllMain, but is fine if we
 * don't need to wait for the thread to complete. Reference:
 * https://devblogs.microsoft.com/oldnewthing/20070904-00/?p=25283
 *
 * @param[in] lpParameter Pointer to telemetry_payload_t (freed by this function)
 * @return 0 on success
 */
static DWORD WINAPI TelemetryThreadProc(_In_opt_ LPVOID lpParameter) {
  telemetry_payload_t *payload = (telemetry_payload_t *)lpParameter;
  if (!payload) {
    DD_LOG_ERROR("TelemetryThreadProc called with NULL payload");
    return 1;
  }

  telemetry_client_t client = {0};
  if (!telemetry_client_initialize(&client)) {
    DD_LOG_ERROR("failed to initialize telemetry client");
    goto cleanup;
  }

  if (!payload->send(&client, payload->content, payload->content_len)) {
    DD_LOG_ERROR("failed to send telemetry");
  }

  telemetry_client_release(&client);

cleanup:
  free(payload->content);
  free(payload);
  return 0;
}

static bool telemetry_send_async(const char *buf, int content_len, telemetry_send_fn send) {
  telemetry_payload_t *payload = malloc(sizeof(telemetry_payload_t));
  if (!payload) {
    DD_LOG_ERROR("failed to allocate telemetry payload");
    return false;
  }

  payload->content = _strdup(buf);
  payload->content_len = content_len;
  payload->send = send;
  if (!payload->content) {
    DD_LOG_ERROR("failed to duplicate telemetry content");
    free(payload);
    return false;
  }

  HANDLE hThread = CreateThread(
      NULL,                 // Default security attributes
      0,                    // Default stack size
      TelemetryThreadProc,  // Thread function
      payload,              // Pass the pre-formatted payload
      0,                    // Start thread immediately
      NULL                  // Don't need thread ID
  );

  if (hThread == NULL) {
    DD_LOG_ERROR("failed to create telemetry thread: error %lu", GetLastError());
    free(payload->content);
    free(payload);
    return false;
  }

  CloseHandle(hThread);
  return true;
}

static bool
injection_metadata_send_raw(telemetry_client_t *client, const char *content, int content_len) {
  dd_http_client_header headers[3];
  headers[0] = (dd_http_client_header){.key = "Content-Type", .value = "application/json"};
  headers[1] = (dd_http_client_header){.key = "DD-Telemetry-API-Version", .value = "v1"};
  headers[2] =
      (dd_http_client_header){.key = "DD-Telemetry-Request-Type", .value = "injection-metadata"};

  return telemetry_client_send(
      client, "/telemetry/proxy/api/v1/apmtelemetry", content, content_len, headers, 3
  );
}

void telemetry_send_metric(dd_telemetry_client_metric metric) {
  if (!config_telemetry_is_enabled()) {
    DD_LOG_INFO("telemetry is disabled by environment variable DD_INSTRUMENTATION_TELEMETRY_ENABLED"
    );
    return;
  }

  // NOTE(@dmehala): init in caller thread to leverage the delay load of `bcrypt`.
  runtime_id_init();

  telemetry_client_t client = {0};
  if (!telemetry_client_initialize(&client)) {
    DD_LOG_ERROR("failed to initialize telemetry client for formatting");
    telemetry_client_release(&client);
    return;
  }

  char buf[2048];
  int content_len = telemetry_metric_get_json(buf, sizeof(buf), &client, metric);
  telemetry_client_release(&client);

  if (content_len < 0 || (size_t)content_len >= sizeof(buf)) {
    DD_LOG_ERROR("telemetry body too large for buffer");
    return;
  }

  telemetry_send_async(buf, content_len, telemetry_metric_send_raw);
}

void telemetry_send_injection_metadata(dd_injection_metadata metadata) {
  if (!config_telemetry_is_enabled()) {
    DD_LOG_INFO("telemetry is disabled by environment variable DD_INSTRUMENTATION_TELEMETRY_ENABLED"
    );
    return;
  }

  runtime_id_init();

  telemetry_client_t client = {0};
  if (!telemetry_client_initialize(&client)) {
    DD_LOG_ERROR("failed to initialize telemetry client for formatting");
    telemetry_client_release(&client);
    return;
  }

  char buf[4096];
  int content_len = telemetry_injection_metadata_get_json(buf, sizeof(buf), &client, metadata);
  telemetry_client_release(&client);

  if (content_len < 0 || (size_t)content_len >= sizeof(buf)) {
    DD_LOG_ERROR("injection-metadata telemetry body too large for buffer");
    return;
  }

  telemetry_send_async(buf, content_len, injection_metadata_send_raw);
}

void telemetry_release(void) {}
