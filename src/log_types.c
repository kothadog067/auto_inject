#include <dd/log_types.h>

#include <string.h>

const char *log_level_to_string(log_level_t level) {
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

log_level_t log_level_from_string(const char *level) {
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
