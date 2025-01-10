#pragma once

#include <stdint.h>

// as appears in
// https://nodejs.org/api/n-api.html#napi_status:~:text=Node%2DAPI%20calls.-,napi_status,-%23
typedef enum {
  napi_ok,
  napi_invalid_arg,
  napi_object_expected,
  napi_string_expected,
  napi_name_expected,
  napi_function_expected,
  napi_number_expected,
  napi_boolean_expected,
  napi_array_expected,
  napi_generic_failure,
  napi_pending_exception,
  napi_cancelled,
  napi_escape_called_twice,
  napi_handle_scope_mismatch,
  napi_callback_scope_mismatch,
  napi_queue_full,
  napi_closing,
  napi_bigint_expected,
  napi_date_expected,
  napi_arraybuffer_expected,
  napi_detachable_arraybuffer_expected,
  napi_would_deadlock, /* unused */
  napi_no_external_buffers_allowed,
  napi_cannot_run_js
} napi_status;

// as appears in
// https://nodejs.org/api/n-api.html#napi_get_node_version:~:text=API%20version%3A%201-,typedef%20struct,-%7B%0A%20%20uint32_t%20major
typedef struct {
  uint32_t major;
  uint32_t minor;
  uint32_t patch;
  const char *release;
} napi_node_version;
