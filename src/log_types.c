#include <dd/log_types.h>
#include <dd/os_compat.h>

#include <ctype.h>
#include <stdbool.h>
#include <stdlib.h>
#include <string.h>
#include "strings.h"

const char *log_level_to_string(log_level level) {
  switch (level) {
    case LOG_ERR:
      return "ERROR";
    case LOG_WARNING:
      return "WARNING";
    case LOG_INFO:
      return "INFO";
    case LOG_DEBUG:
      return "DEBUG";
    case LOG_CRIT:
      return "CRITICAL";
    case LOG_NONE:
      return "OFF";
    default:
      return "UNKNOWN";
  }
}

/**
 * @brief a safer strncasecmp that checks for null terminator
 *
 * @param s1 a constant string
 * @param s2 a string literal string to compare with
 * @param n the length of s2
 * @return true
 * @return false
 *
 * @note s2 must be a string literal to avoid undefined behavior
 */
static inline bool strncasecmpnull(const char *s1, const char *s2, size_t n) {
  if (s1 == NULL || s2 == NULL) {
    return false;
  }
  return strncasecmp(s1, s2, n) == 0 && s1[n] == '\0';
}

#define STRNCASECMPNULL(s1, s2) strncasecmpnull(s1, s2, sizeof(s2) - 1)

log_level log_level_from_string(const char *level) {
  if (STRNCASECMPNULL(level, "ERROR")) {
    return LOG_ERR;
  }

  if (STRNCASECMPNULL(level, "WARNING") || STRNCASECMPNULL(level, "WARN")) {
    return LOG_WARNING;
  }

  if (STRNCASECMPNULL(level, "INFO")) {
    return LOG_INFO;
  }

  if (STRNCASECMPNULL(level, "DEBUG") || STRNCASECMPNULL(level, "TRACE")) {
    return LOG_DEBUG;
  }

  if (STRNCASECMPNULL(level, "CRITICAL")) {
    return LOG_CRIT;
  }

  return LOG_NONE;  // OFF will be treated as LOG_NONE
}

log_sink log_sink_from_string(const char *sink) {
  if (STRNCASECMPNULL(sink, "stdout")) {
    return LOG_SINK_STDOUT;
  }

  if (STRNCASECMPNULL(sink, "stderr")) {
    return LOG_SINK_STDERR;
  }

  if (STRNCASECMPNULL(sink, "syslog")) {
    return LOG_SINK_SYSLOG;
  }

  // Treat absolute paths as file sinks
  if (sink != NULL && sink[0] == '/') {
    return LOG_SINK_FILE;
  }

  return LOG_SINK_TYPE_UNKNOWN;  // unknown
}

bool string_represents_number(const char *str) {
  if (!str || *str == '\0') {
    return false;
  }

  // Check if it's a number (e.g., "1", "2", "7")
  while (*str) {
    if (!isdigit((unsigned char)*str)) {
      break;
    }
    str++;
  }
  return *str == '\0';
}

log_sink parse_log_sink_from_environment_variable(const char *envar_sinks) {
  if (!envar_sinks || *envar_sinks == '\0') {
    return LOG_SINK_UNKNOWN;
  }

  log_sink sinks = 0;
  if (string_represents_number(envar_sinks)) {
    // If the string is a number, treat it as a bitmask
    sinks = (log_sink)strtoul(envar_sinks, NULL, 10);
    return sinks;
  } else {
    // If the string is not a number, treat it as string represeting a single sink
    return log_sink_from_string(envar_sinks);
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
