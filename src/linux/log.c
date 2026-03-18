#include <dd/crashtracker.h>
#include <dd/log.h>

#include "../fopen.h"

void log_init(void) {
  DD_STAGE(LOG_INIT);

  if (config_log_sinks() & LOG_SINK_SYSLOG) {
    // Initialize syslog
    openlog(config_log_syslog_ident(), LOG_PID, LOG_USER);
  }

  if (config_log_sinks() & LOG_SINK_FILE) {
    const char *path = config_log_file_path();
    if (path) {
      FILE *log_file = fopen(path, "a" FOPEN_CLOEXEC);
      if (!log_file) {
        DD_LOG_WARNING("Failed to open log_file: '%s'", path);
      } else {
        setvbuf(log_file, NULL, _IONBF, 0);
        config_set_log_file_stream(log_file);
      }
    }
  }

  DD_LOG_DEBUG("debug flag set, running injection");
}

void log_shutdown(void) {
  FILE *stream = config_log_file_stream();
  if (stream) {
    fflush(stream);
    fclose(stream);
    config_set_log_file_stream(NULL);
  }
  closelog();
}
