
#include <dd/config.h>
#include <dd/inject.h>
#include <dd/log.h>

#include <stdarg.h>
#include <stdbool.h>
#include <stdio.h>
#include <syslog.h>
#include <time.h>

void debug_print_pre() {
  debug_print("[datadog_preload_hook][%d] ", getpid());
}

__attribute__((format(printf, 1, 2))) void debug_print(const char *format, ...) {
  if (!config_is_debug()) {
    return;
  }
  va_list args;
  va_start(args, format);
  // Need these pragmas to avoid a non-literal format string error.
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wformat-nonliteral"
  fprintf(stderr, format, args);
#pragma GCC diagnostic pop
  va_end(args);
}

__attribute__((format(printf, 1, 2))) void debug_println(const char *format, ...) {
  if (!config_is_debug()) {
    return;
  }
  va_list args;
  va_start(args, format);
  // Need these pragmas to avoid a non-literal format string error.
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wformat-nonliteral"
  debug_print("[datadog_preload_hook][%d] ", getpid());
  debug_print(format, args);
  debug_print("\n");
#pragma GCC diagnostic pop
  va_end(args);
}

bool log_init() {
  // Enable syslog if configured
  if (config_log_sinks() & LOG_SINK_SYSLOG) {
    openlog(config_log_syslog_ident(), LOG_PID | LOG_NDELAY, LOG_USER);  // or LOG_DAEMON, etc.
  }

  return true;
}

bool log_close() {
  // Close syslog if it was opened
  if (config_log_sinks() & LOG_SINK_SYSLOG) {
    closelog();
  }

  return true;
}
