#include <stdlib.h>
#include <string.h>
#include <windows.h>

#include <dd/log.h>
#include <dd/runtime_id.h>
#include <dd/telemetry.h>

// Count NULL-terminated array size
static size_t count_array(const void **arr) {
  size_t count = 0;
  if (arr) {
    while (arr[count] != NULL) {
      count++;
    }
  }
  return count;
}

// Free NULL-terminated pointer array (generic function)
static void free_ptr_array(void **arr) {
  if (!arr) {
    return;
  }
  for (size_t i = 0; arr[i] != NULL; i++) {
    free(arr[i]);
  }
  free(arr);
}

// Duplicate NULL terminated string array
static char **dup_string_array(const char **src) {
  if (!src) {
    return NULL;
  }

  size_t count = count_array((const void **)src);
  char **dst = malloc((count + 1) * sizeof(char *));
  if (!dst) {
    return NULL;
  }

  for (size_t i = 0; i < count; i++) {
    dst[i] = _strdup(src[i]);
    if (!dst[i]) {
      dst[i] = NULL;  // Mark end of array for free_ptr_array
      free_ptr_array((void **)dst);
      return NULL;
    }
  }
  dst[count] = NULL;
  return dst;
}

// Duplicate points array
static dd_telemetry_client_metric_point **dup_points_array(
    const dd_telemetry_client_metric_point **src
) {
  if (!src) {
    return NULL;
  }

  size_t count = count_array((const void **)src);
  dd_telemetry_client_metric_point **dst =
      malloc((count + 1) * sizeof(dd_telemetry_client_metric_point *));
  if (!dst) {
    return NULL;
  }

  for (size_t i = 0; i < count; i++) {
    dst[i] = malloc(sizeof(dd_telemetry_client_metric_point));
    if (!dst[i]) {
      dst[i] = NULL;  // Mark end of array for free_ptr_array
      free_ptr_array((void **)dst);
      return NULL;
    }
    *dst[i] = *src[i];  // Copy struct content
  }
  dst[count] = NULL;
  return dst;
}

// Free deep copied metric
static void metric_free(dd_telemetry_client_metric *metric) {
  if (!metric) {
    return;
  }
  if (metric->name) {
    free((void *)metric->name);
  }
  free_ptr_array((void **)metric->points);
  free_ptr_array((void **)metric->tags);
  free(metric);
}

// Deep copy metric
static dd_telemetry_client_metric *metric_deep_copy(const dd_telemetry_client_metric *src) {
  dd_telemetry_client_metric *dst = malloc(sizeof(dd_telemetry_client_metric));
  if (!dst) {
    return NULL;
  }

  // Zero-initialize destination to avoid accidentally sharing pointers with the
  // source if new pointer fields are added in the struct.
  memset(dst, 0, sizeof(*dst));
  dst->type = src->type;
  dst->common = src->common;

  dst->name = src->name ? _strdup(src->name) : NULL;
  dst->points = dup_points_array(src->points);
  dst->tags = (const char **)dup_string_array(src->tags);

  // Check if any allocation failed
  if ((src->name && !dst->name) || (src->points && !dst->points) || (src->tags && !dst->tags)) {
    metric_free(dst);
    return NULL;
  }

  return dst;
}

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
 * @param[in] lpParameter Pointer to copied metric (must be freed by this function)
 * @return 0 on success
 */
static DWORD WINAPI TelemetryThreadProc(_In_opt_ LPVOID lpParameter) {
  // NOTE(@dmehala): init in telemetry thread to leverage the delay load of `bcrypt`.
  runtime_id_init();

  dd_telemetry_client_metric *metric = (dd_telemetry_client_metric *)lpParameter;
  if (!metric) {
    DD_LOG_ERROR("TelemetryThreadProc called with NULL metric");
    return 1;
  }

  telemetry_client_t client = {0};
  if (!telemetry_client_initialize(&client)) {
    DD_LOG_ERROR("failed to initialize telemetry client");
    goto cleanup;
  }

  if (!telemetry_client_send_metric(&client, *metric)) {
    DD_LOG_ERROR("failed to send telemetry metric");
    goto cleanup;
  }

cleanup:
  metric_free(metric);
  telemetry_client_release(&client);
  return 0;
}

void telemetry_send_metric(dd_telemetry_client_metric metric) {
  if (!config_telemetry_is_enabled()) {
    DD_LOG_INFO("telemetry is disabled by environment variable DD_INSTRUMENTATION_TELEMETRY_ENABLED"
    );
    return;
  }

  dd_telemetry_client_metric *copy = metric_deep_copy(&metric);
  if (!copy) {
    DD_LOG_ERROR("failed to copy metric for async send");
    return;
  }

  HANDLE hThread = CreateThread(
      NULL,                 // Default security attributes
      0,                    // Default stack size
      TelemetryThreadProc,  // Thread function
      copy,                 // Pass the copied metric to the thread
      0,                    // Start thread immediately
      NULL                  // Don't need thread ID
  );

  if (hThread == NULL) {
    DD_LOG_ERROR("failed to create telemetry thread: error %lu", GetLastError());
    metric_free(copy);
  } else {
    // Close the handle as we don't need to wait for the thread
    // The thread will run independently and clean up after itself
    CloseHandle(hThread);
  }
}

void telemetry_release(void) {}
