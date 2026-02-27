#define _GNU_SOURCE
#include <stdbool.h>

#ifdef _WIN32
#include <windows.h>
#else
#include <time.h>
#endif

#include <dd/injection_metadata_tracker.h>
#include <dd/log.h>
#include <dd/telemetry.h>

static dd_injection_metadata g_metadata = {
    .component = "injector-c",
    .result = INJECTION_RESULT_ABORT,
    .result_class = INJECTION_RESULT_CLASS_UNKNOWN,
};

static bool g_suppress_telemetry = false;

void injection_metadata_tracker_init(const char *component_version) {
  g_metadata.component_version = component_version;
}

void set_injection_metadata_command_line(const char *command_line) {
  g_metadata.command_line = command_line;
}

void set_injection_metadata_language(const char *language) {
  g_metadata.language = language;
}

void set_injection_metadata_abort_due_to_wls(void) {
  g_metadata.result = INJECTION_RESULT_ABORT;
  g_metadata.result_class = INJECTION_RESULT_CLASS_WORKLOAD_SELECTION;
  g_metadata.result_reason = "rejected by workload selection";
}

void set_injection_metadata_abort_due_to_disabled(void) {
  g_metadata.result = INJECTION_RESULT_ABORT;
  g_metadata.result_class = INJECTION_RESULT_CLASS_DISABLED;
  g_metadata.result_reason = "injection disabled by configuration (discovery)";
}

void set_injection_metadata_abort_due_to_unsafe_exe(void) {
  g_metadata.result = INJECTION_RESULT_ABORT;
  g_metadata.result_class = INJECTION_RESULT_CLASS_INTERNAL_ERROR;
  g_metadata.result_reason = "unsafe executable detected (ksh9)";
}

void set_injection_metadata_abort_due_to_language_unknown(void) {
  g_metadata.result = INJECTION_RESULT_ABORT;
  g_metadata.result_class = INJECTION_RESULT_CLASS_LANGUAGE_UNKNOWN;
  g_metadata.result_reason = "language not detected or supported";
}

void set_injection_metadata_success_reexec(void) {
  g_metadata.result = INJECTION_RESULT_SUCCESS;
  g_metadata.result_class = INJECTION_RESULT_CLASS_SUCCESS;
  g_metadata.result_reason = "re-executed process, previously injected";
}

void set_injection_metadata_success(void) {
  g_metadata.result = INJECTION_RESULT_SUCCESS;
  g_metadata.result_class = INJECTION_RESULT_CLASS_SUCCESS;
  g_metadata.result_reason = "";
}

void set_injection_metadata_abort_not_installed(void) {
  g_metadata.result = INJECTION_RESULT_ABORT;
  g_metadata.result_class = INJECTION_RESULT_CLASS_INCORRECT_INSTALLATION;
  g_metadata.result_reason = "Not installed";
}

void set_injection_metadata_abort_already_instrumented(void) {
  g_metadata.result = INJECTION_RESULT_ABORT;
  g_metadata.result_class = INJECTION_RESULT_CLASS_ALREADY_INSTRUMENTED;
  g_metadata.result_reason = "Service is already instrumented";
}

void set_injection_metadata_abort_not_service(const char *reason) {
  g_metadata.result = INJECTION_RESULT_ABORT;
  g_metadata.result_class = INJECTION_RESULT_CLASS_INCOMPATIBLE_RUNTIME;
  g_metadata.result_reason = reason;
}

void set_injection_metadata_abort_builtin(void) {
  g_metadata.result = INJECTION_RESULT_ABORT;
  g_metadata.result_class = INJECTION_RESULT_CLASS_INCOMPATIBLE_RUNTIME;
  g_metadata.result_reason = "Builtin function";
  g_suppress_telemetry = true;
}

void set_injection_metadata_abort_incompatible_runtime(const char *reason) {
  g_metadata.result = INJECTION_RESULT_ABORT;
  g_metadata.result_class = INJECTION_RESULT_CLASS_INCOMPATIBLE_RUNTIME;
  g_metadata.result_reason = reason;
}

void set_injection_metadata_error_internal(const char *reason) {
  g_metadata.result = INJECTION_RESULT_ERROR;
  g_metadata.result_class = INJECTION_RESULT_CLASS_INTERNAL_ERROR;
  g_metadata.result_reason = reason;
}

void send_injection_metadata(void) {
  if (g_suppress_telemetry) {
    return;
  }

#ifdef _WIN32
  FILETIME ft;
  GetSystemTimeAsFileTime(&ft);
  // FILETIME is 100-nanosecond intervals since 1601-01-01. Convert to Unix epoch milliseconds.
  ULARGE_INTEGER uli;
  uli.LowPart = ft.dwLowDateTime;
  uli.HighPart = ft.dwHighDateTime;
  g_metadata.timestamp_millis = (long long)(uli.QuadPart / 10000 - 11644473600000LL);
#else
  struct timespec ts;
  clock_gettime(CLOCK_REALTIME, &ts);
  g_metadata.timestamp_millis = (long long)ts.tv_sec * 1000 + ts.tv_nsec / 1000000;
#endif

  DD_LOG_DEBUG(
      "sending injection-metadata telemetry: reason='%s'",
      g_metadata.result_reason ? g_metadata.result_reason : ""
  );
  telemetry_send_injection_metadata(g_metadata);
}
