#define _GNU_SOURCE

#include <dd/injection_metadata.h>

const char *injection_result_to_string(injection_result_t r) {
  switch (r) {
    case INJECTION_RESULT_SUCCESS:
      return "success";
    case INJECTION_RESULT_ABORT:
      return "abort";
    case INJECTION_RESULT_ERROR:
      return "error";
    case INJECTION_RESULT_UNKNOWN:
    default:
      return "unknown";
  }
}

const char *injection_result_class_to_string(injection_result_class_t c) {
  switch (c) {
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
    case INJECTION_RESULT_CLASS_SUCCESS:
      return "success";
    case INJECTION_RESULT_CLASS_CRASH:
      return "crash";
    case INJECTION_RESULT_CLASS_UNKNOWN:
    default:
      return "unknown";
  }
}
