#pragma once

#include <dd/config.h>
#include <dd/log_types.h>
#include <dd/platform.h>
#include <stdbool.h>
#include <unistd.h>
#include <time.h>

/**
 * @brief Initialize the log system.
 * This will get configuration from the config module as opposed to using the default values.
 *
 * @return true
 * @return false
 */
bool log_init();

/**
 * @brief Terminate the log system.
 * This will close any open log files or connections.
 *
 * @return true
 * @return false
 */
bool log_close();

/**
 * @brief Emit a log message to the syslog.
 *
 * This macro sends a formatted log message to the syslog with the specified log level.
 *
 * @param level The log level of the message.
 * @param fmt The format string for the log message.
 * @param ... The arguments for the format string.
 */
#define __LOG_EMIT_SYSLOG(level, fmt, ...)                                                         \
  do {                                                                                             \
    syslog(level, fmt, ##__VA_ARGS__);                                                             \
  } while (0)

/**
 * @brief Emits a log message to the specified stream.
 *
 * This macro formats and writes a log message to the given output stream.
 * It includes the log level, file name, line number, and a formatted message.
 *
 * @param stream The output stream to write the log message to (e.g., stdout, stderr).
 * @param level The log level (e.g., DEBUG, INFO, WARN, ERROR).
 * @param file The name of the source file where the log is emitted.
 * @param line The line number in the source file where the log is emitted.
 * @param fmt The format string for the log message (similar to printf).
 * @param ... The variadic arguments corresponding to the format string.
 *
 * @note This macro appends a newline character to the end of the log message.
 */
#define __LOG_EMIT_STREAM(stream, level, file, line, fmt, ...)                                     \
  do {                                                                                             \
    fprintf(                                                                                       \
        stream, "<%s>%lu %s %s[%d]: [%s:%d] ", log_levelo_string(level), time(NULL),                   \
        platform_hostname(), config_log_syslog_ident(), getpid(), file, line                     \
    );                                                                                             \
    fprintf(stream, fmt __VA_OPT__(, )##__VA_ARGS__);                                              \
    fputc('\n', stream);                                                                           \
  } while (0)

/**
 * @brief Internal logging macro.
 *
 * This macro handles the logging logic based on the log level and configured log sinks.
 * It checks if the specified log level is greater than or equal to the current log level,
 * and emits the log message to the appropriate sinks (stderr, stdout, syslog).
 *
 * @param lvl The log level of the message.
 * @param fmt The format string for the log message.
 * @param ... The variadic arguments corresponding to the format string.
 *
 * @note This macro is not intended to be used directly. Use the LOG_ERROR, LOG_WARNING,
 * LOG_INFO, or LOG_DEBUG macros instead.
 */
#define __LOG_INTERNAL(lvl, fmt, ...)                                                              \
  do {                                                                                             \
    if ((lvl) <= config_log_level()) {                                                                \
      if (config_log_sinks() & LOG_SINK_STDERR)                                                       \
        __LOG_EMIT_STREAM(stderr, lvl, __FILE__, __LINE__, fmt, ##__VA_ARGS__);                    \
      if (config_log_sinks() & LOG_SINK_STDOUT)                                                       \
        __LOG_EMIT_STREAM(stdout, lvl, __FILE__, __LINE__, fmt, ##__VA_ARGS__);                    \
      if (config_log_sinks() & LOG_SINK_SYSLOG)                                                       \
        __LOG_EMIT_SYSLOG(lvl, fmt, ##__VA_ARGS__);                                                \
    }                                                                                              \
  } while (0)

#define DD_LOG_ERROR(fmt, ...) __LOG_INTERNAL(LOG_ERR, fmt, ##__VA_ARGS__)
#define DD_LOG_WARNING(fmt, ...) __LOG_INTERNAL(LOG_WARNING, fmt, ##__VA_ARGS__)
#define DD_LOG_INFO(fmt, ...) __LOG_INTERNAL(LOG_INFO, fmt, ##__VA_ARGS__)
#define DD_LOG_DEBUG(fmt, ...) __LOG_INTERNAL(LOG_DEBUG, fmt, ##__VA_ARGS__)
