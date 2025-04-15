#pragma once

#include <stddef.h>
#include <syslog.h>

// add a new log level to support unknown/or no logging
#define LOG_NONE LOG_EMERG

// Sink types as enum
typedef enum {
    LOG_SINK_TYPE_STDOUT = 0,
    LOG_SINK_TYPE_STDERR,
    LOG_SINK_TYPE_SYSLOG,
    LOG_SINK_TYPE_FILE, // TODO (not implemented yet)
    LOG_SINK_TYPE_MAX  // used for boundry checking
} LogSinkType;

// Bitmask sink flags using enum values
#define LOG_SINK_STDOUT  (1 << LOG_SINK_TYPE_STDOUT)
#define LOG_SINK_STDERR  (1 << LOG_SINK_TYPE_STDERR)
#define LOG_SINK_SYSLOG  (1 << LOG_SINK_TYPE_SYSLOG)
#define LOG_SINK_DEFAULT (LOG_SINK_STDERR | LOG_SINK_SYSLOG)

// type alias for log sink
typedef unsigned int log_sink_t;

// defaults
#define LOG_SINK_DEFAULT (LOG_SINK_STDERR | LOG_SINK_SYSLOG)
#define LOG_LEVEL_DEFAULT LOG_NONE
// TODO: accept from CFLAGS
#define LOG_SYSLOG_IDENT_DEFAULT "dd_inject"
#define LOG_SYSLOG_IDENT_ENV "DD_LOG_SYSLOG_IDENT"

#define LOG_SINKS_ENV "DD_LOG_SINKS"
#define LOG_LEVEL_ENV "DD_LOG_LEVEL"

typedef size_t log_level_t;

/**
 * @brief Get the string representation of a log level.
 *
 * @param level The log level to convert.
 * @return const char* The string representation of the log level.
 */
const char *log_level_to_string(log_level_t level);

/**
 * @brief Convert a string to a log level.
 *
 * @param level The string representation of the log level.
 * @return log_level_t The corresponding log level.
 */
log_level_t log_level_from_string(const char* level);
