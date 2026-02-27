#pragma once

#include <stddef.h>

#include <dd/telemetry_client.h>

typedef enum {
  INJECTION_RESULT_SUCCESS,
  INJECTION_RESULT_ABORT,
  INJECTION_RESULT_ERROR,
  INJECTION_RESULT_DISCOVERY,
  INJECTION_RESULT_UNKNOWN,
} dd_injection_result;

typedef enum {
  INJECTION_RESULT_CLASS_SUCCESS,
  INJECTION_RESULT_CLASS_INCOMPATIBLE_RUNTIME,
  INJECTION_RESULT_CLASS_ALREADY_INSTRUMENTED,
  INJECTION_RESULT_CLASS_INCORRECT_INSTALLATION,
  INJECTION_RESULT_CLASS_LANGUAGE_UNKNOWN,
  INJECTION_RESULT_CLASS_INTERNAL_ERROR,
  INJECTION_RESULT_CLASS_CRASH,
  INJECTION_RESULT_CLASS_DISCOVERY,
  INJECTION_RESULT_CLASS_DISABLED,
  INJECTION_RESULT_CLASS_WORKLOAD_SELECTION,
  INJECTION_RESULT_CLASS_UNKNOWN,
} dd_injection_result_class;

typedef struct {
  const char *component;
  const char *component_version;
  dd_injection_result result;
  const char *result_reason;
  dd_injection_result_class result_class;
  const char *command_line;
  long long timestamp_millis;
  long long create_time_millis;
  const char *language;
} dd_injection_metadata;

int telemetry_injection_metadata_get_json(
    char *buf,
    size_t size,
    telemetry_client_t *client,
    dd_injection_metadata metadata
);
bool telemetry_injection_metadata_send(telemetry_client_t *client, dd_injection_metadata metadata);
