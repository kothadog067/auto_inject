#include <dd/log_types.h>

#include <string.h>
#include <strings.h>

const char *log_levelo_string(log_level level) {
  switch (level) {
    case LOG_ERR:
      return "ERROR";
    case LOG_WARNING:
      return "WARNING";
    case LOG_INFO:
      return "INFO";
    case LOG_DEBUG:
      return "DEBUG";
    default:
      return "UNKNOWN";
  }
}

log_level log_level_from_string(const char *level) {
  if (strncmp(level, "ERROR", 5) == 0) {
    return LOG_ERR;
  } else if (strncmp(level, "WARNING", 7) == 0) {
    return LOG_WARNING;
  } else if (strncmp(level, "INFO", 4) == 0) {
    return LOG_INFO;
  } else if (strncmp(level, "DEBUG", 5) == 0) {
    return LOG_DEBUG;
  } else {
    return LOG_NONE;
  }
}

log_sink log_sink_from_string(const char *sink) {
    if (strncasecmp(sink, "stdout", 6) == 0) {
        return LOG_SINK_STDOUT;
    } else if (strncasecmp(sink, "stderr", 6) == 0) {
        return LOG_SINK_STDERR;
    } else if (strncasecmp(sink, "syslog", 6) == 0) {
        return LOG_SINK_SYSLOG;
    } else {
        return LOG_SING_TYPE_UNKNOWN;    // unknown
    }
}

const char *log_sink_to_string(log_sink sink) {
    switch (sink) {
        case LOG_SINK_STDOUT:
            return "stdout";
        case LOG_SINK_STDERR:
            return "stderr";
        case LOG_SINK_SYSLOG:
            return "syslog";
        default:
            return "";
    }
}

