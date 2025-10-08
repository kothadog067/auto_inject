#include <dd/crashtracker.h>
#include <dd/log.h>

bool log_init() {
  DD_STAGE(LOG_INIT);

  if (config_log_sinks() & LOG_SINK_SYSLOG) {
    // Initialize syslog
    openlog(config_log_syslog_ident(), LOG_PID, LOG_USER);
  }

  return true;
}

bool log_shutdown() {
  // Shutdown the log system
  closelog();
  return true;
}
