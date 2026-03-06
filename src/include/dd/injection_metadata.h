#pragma once

#include <stdint.h>

/**
 * Injection result. Matches preload_go/metadata/metadata.go Result.
 * Used in injection-metadata telemetry payload.
 */
typedef enum {
  INJECTION_RESULT_SUCCESS,
  INJECTION_RESULT_ABORT,
  INJECTION_RESULT_ERROR,
  INJECTION_RESULT_UNKNOWN,
} injection_result_t;

/** Returns the string value for JSON (e.g. "success", "abort"). */
const char *injection_result_to_string(injection_result_t result);

/**
 * Result class. Matches preload_go/metadata/metadata.go ResultClass.
 * Used in injection-metadata telemetry payload.
 */
typedef enum {
  INJECTION_RESULT_CLASS_INCOMPATIBLE_RUNTIME,
  INJECTION_RESULT_CLASS_ALREADY_INSTRUMENTED,
  INJECTION_RESULT_CLASS_INCORRECT_INSTALLATION,
  INJECTION_RESULT_CLASS_LANGUAGE_UNKNOWN,
  INJECTION_RESULT_CLASS_INTERNAL_ERROR,
  INJECTION_RESULT_CLASS_SUCCESS,
  INJECTION_RESULT_CLASS_CRASH,
  INJECTION_RESULT_CLASS_UNKNOWN,
} injection_result_class_t;

/** Returns the string value for JSON (e.g. "success", "internal_error"). */
const char *injection_result_class_to_string(injection_result_class_t c);

typedef struct {
  const char *component;
  const char *component_version;
  injection_result_t result;
  const char *result_reason;
  injection_result_class_t result_class;
  const char *runtime_id;
  const char *command_line;
  int64_t timestamp_millis;
  int64_t create_time_millis;
  const char *language;
} injection_metadata_t;
