#pragma once

#include <stdbool.h>
#include <stddef.h>
#include <syslog.h>

// add a new log level to support unknown/or no logging
#define LOG_NONE LOG_EMERG

// Sink types as enum
typedef enum {
  LOG_SINK_TYPE_UNKNOWN = 0,
  LOG_SINK_TYPE_STDOUT,
  LOG_SINK_TYPE_STDERR,
  LOG_SINK_TYPE_SYSLOG,
  LOG_SINK_TYPE_FILE,  // TODO (not implemented yet)
  LOG_SINK_TYPE_MAX    // used for boundary checking
} LogSinkType;

// Bitmask sink flags using enum values
#define LOG_SINK_UNKNOWN (1 << LOG_SINK_TYPE_UNKNOWN)
#define LOG_SINK_STDOUT (1 << LOG_SINK_TYPE_STDOUT)
#define LOG_SINK_STDERR (1 << LOG_SINK_TYPE_STDERR)
#define LOG_SINK_SYSLOG (1 << LOG_SINK_TYPE_SYSLOG)
#define LOG_SINK_MAX (1 << LOG_SINK_TYPE_MAX)
#define LOG_SINK_DEFAULT (LOG_SINK_STDERR | LOG_SINK_SYSLOG)

// type alias for log sink
typedef unsigned int log_sink;

// defaults
#define LOG_SINK_DEFAULT (LOG_SINK_STDERR | LOG_SINK_SYSLOG)
#define LOG_LEVEL_DEFAULT LOG_NONE

#ifdef LOG_SYSLOG_IDENT
#define LOG_SYSLOG_IDENT_DEFAULT LOG_SYSLOG_IDENT
#else
#pragma message "LOG_SYSLOG_IDENT is undefined, using '" LOG_SYSLOG_IDENT_DEFAULT                  \
                "' as syslog ident"
#define LOG_SYSLOG_IDENT_DEFAULT "datadog_preload_hook"
#endif

#define LOG_SINKS_ENV "DD_INJECT_LOG_SINKS"
#define LOG_LEVEL_ENV "DD_INJECT_LOG_LEVEL"

#define LOG_SINK_PATH_ENV "DD_APM_INSTRUMENTATION_OUTPUT_PATHS"

typedef size_t log_level;

/**
 * @brief Get the string representation of a log level.
 *
 * @param level The log level to convert.
 * @return const char* The string representation of the log level.
 */
const char *log_level_to_string(log_level level);

/**
 * @brief Convert a string to a log level.
 *
 * @param level The string representation of the log level.
 * @return log_level The corresponding log level.
 */
log_level log_level_from_string(const char *level);

/**
 * @brief Convert an environment variable string to a log sink.
 * the string can be a bitmask of sinks or a string representation of a SINGLE sink.
 * @param sink
 * @return log_sink
 */
log_sink log_sink_from_environment_variable(const char *envar_sinks);

/**
 * @brief Convert a log sink to a string representation.
 *
 * @param sink The log sink to convert.
 * @return const char* The string representation of the log sink.
 */
const char *log_sink_to_string(log_sink sink);

/**
 * @brief Convert a string to a log sink.
 *
 * @param sink The string representation of the log sink.
 * @return log_sink The corresponding log sink.
 */
log_sink log_sink_from_string(const char *sink);

/**
 * @brief test if a string represents a number.
 *
 * @param str The string to test.
 * @return true if the string represents a number, false otherwise.
 */
bool string_represents_number(const char *str);
