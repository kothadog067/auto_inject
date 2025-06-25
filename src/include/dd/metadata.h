#pragma once

#define MAX_STR_LEN 256
#define INJECTOR_COMPONENT "injector"

/**
 * @brief Represents the result of an injection operation.
 */
typedef enum {
  RESULT_OK,
  RESULT_SKIPPED,
  RESULT_ERROR,
} injection_result_t;

/**
 * @brief Classifies the result of an injection operation.
 */
typedef enum {
  RESULT_CLASS_SUCCESS,
  RESULT_CLASS_ALREADY_INSTRUMENTED,
  RESULT_CLASS_NOT_SUPPORTED,
  RESULT_CLASS_ERROR,
} injection_result_class_t;

/**
 * @brief Represents metadata about the injection event from the injector.
 */
typedef struct injection_metadata {
  char component[MAX_STR_LEN];            // e.g., "python"
  char component_version[MAX_STR_LEN];    // e.g., "3.5.1"
  injection_result_t result;              // e.g., RESULT_SKIPPED
  char result_reason[MAX_STR_LEN];        // e.g., "the ddtrace package was already present"
  injection_result_class_t result_class;  // e.g., RESULT_CLASS_ALREADY_INSTRUMENTED
  char runtime_id[MAX_STR_LEN];           // e.g., UUID string
  char command_line[MAX_STR_LEN];         // e.g., "/usr/bin/python3 app.py --port 8080"
  int64_t timestamp_millis;               // milliseconds since epoch
  int64_t create_time_millis;             // milliseconds since epoch
  char language[MAX_STR_LEN];             // e.g., "python"
} injection_metadata_t;

/**
 * @brief records metadata about the current process to memfd.
 *
 * @return void
 */
void record_memfd_info();

/**
 * @brief Create a inject metadata object
 *
 * @param result
 * @param result_class
 * @param result_reason
 * @return injection_metadata_t*
 */
injection_metadata_t *create_injection_metadata(
    injection_result_t result,
    injection_result_class_t result_class,
    const char *result_reason
);

/**
 * @brief Submits the injection metadata to the telemetry proxy.
 *
 * @return void
 */
void submit_injection_metadata(injection_metadata_t *metadata);
