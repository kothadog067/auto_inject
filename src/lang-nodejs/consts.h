#pragma once

#include <stdint.h>

#include <dd/variables.h>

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

#define NODE_OPTIONS "NODE_OPTIONS"

#define STABLE_PATH "/stable"
#define EXPERIMENT_PATH "/experiment"

#define NODEJS_DEFAULT_BASE_PATH                                               \
  DD_DEFAULT_INSTALL_BASE_PATH "/datadog-apm-library-js"

#define NODEJS_DDTRACE_PATH "/node_modules/dd-trace"
#define NODEJS_INITJS_PATH NODEJS_DDTRACE_PATH "/init.js"
#define NODEJS_INITIALIZEMJS_PATH NODEJS_DDTRACE_PATH "/initialize.mjs"

#define NODEJS_DEFAULT_INITJS_PATH_STABLE                                      \
  NODEJS_DEFAULT_BASE_PATH STABLE_PATH NODEJS_INITJS_PATH
#define NODEJS_DEFAULT_INITJS_PATH_EXPERIMENT                                  \
  NODEJS_DEFAULT_BASE_PATH EXPERIMENT_PATH NODEJS_INITJS_PATH

#define NODEJS_DEFAULT_INITIALIZEMJS_PATH_STABLE                               \
  NODEJS_DEFAULT_BASE_PATH STABLE_PATH NODEJS_INITIALIZEMJS_PATH
#define NODEJS_DEFAULT_INITIALIZEMJS_PATH_EXPERIMENT                           \
  NODEJS_DEFAULT_BASE_PATH EXPERIMENT_PATH NODEJS_INITIALIZEMJS_PATH

#define NODEJS_IMPORT "--import"
#define NODEJS_REQUIRE "--require"
#define NODEJS_LOADER "--loader"
