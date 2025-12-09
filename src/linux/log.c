#include <dd/crashtracker.h>
#include <dd/log.h>

bool log_init(void) {
  DD_STAGE(LOG_INIT);

  if (config_log_sinks() & LOG_SINK_SYSLOG) {
    // Initialize syslog
    openlog(config_log_syslog_ident(), LOG_PID, LOG_USER);
  }

  DD_LOG_DEBUG("debug flag set, running injection");
  return true;
}

bool log_shutdown(void) {
  // Shutdown the log system
  closelog();
  return true;
}
