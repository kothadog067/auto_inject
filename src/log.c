#include <dd/log.h>

bool log_init() {
  #ifndef _WIN32
  if (config_log_sinks() & LOG_SINK_SYSLOG) {
    // Initialize syslog
    openlog(config_log_syslog_ident(), LOG_PID, LOG_USER);
  }
  #endif

  return true;
}

bool log_shutdown() {
  // Shutdown the log system
  #ifndef _WIN32
  closelog();
  #endif
  return true;
}
