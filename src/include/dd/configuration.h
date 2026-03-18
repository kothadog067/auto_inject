#pragma once

#include <dd/env.h>
#include <dd/log_types.h>
#include <dd/platform_types.h>
#include <stdbool.h>
#include <stdio.h>

/**
 * @brief performs the global config initialization.
 *
 */
void config_init(void);

/**
 * @brief chereturns true when the injector is configured to attempt injection.
 *
 * @return true
 * @return false
 */
bool config_is_enabled(void);

/**
 * @brief returns true when the injector should emit telemetry.
 *
 * @return true
 * @return false
 */
bool config_telemetry_is_enabled(void);

/**
 * @brief returns the syslog identifier.
 *
 * @return const char*
 */
const char *config_log_syslog_ident(void);

/**
 * @brief returns the configured log sinks.
 *
 * @return log_sink
 */
log_sink config_log_sinks(void);

/**
 * @brief returns the configured log level.
 *
 * @return log_level
 */
log_level config_log_level(void);

/**
 * @brief returns the injection platform.
 * supported platforms are defined in #platform_injection_types enum.
 *
 * @return platform_injection_types
 */
platform_injection_types config_injection_platform(void);

/**
 * @brief returns the injection platform as a string.
 *
 * @return const char*
 */
const char *config_injection_platform_str(void);

/**
 * @brief [INTERNAL/TEMPORARY] returns true if the process should be injected with the environment
 * variables computed by the C code, rather than those provided by the Go process.
 *
 * @return true
 * @return false
 */
bool config_new_injection_mode(void);

/**
 * @brief returns true if the log level is set to debug or higher.
 *
 * @return true if the log level is debug or higher, false otherwise.
 */
bool config_is_debug(void);

/**
 * @brief returns the configured log file path, or NULL if not set.
 *
 * @return const char* the file path, or NULL.
 */
const char *config_log_file_path(void);

/**
 * @brief returns true if the crash tracker is enabled.
 *
 * @return true
 * @return false
 */
bool config_is_crashtracker_enabled(void);

/**
 * @brief the file to be used in the file log sink
 *
 * @return a file descriptor
 */
FILE *config_log_file_stream(void);

/**
 * @brief sets the file stream for the file log sink.
 *
 * @param stream the file stream to set, or NULL to clear.
 */
void config_set_log_file_stream(FILE *stream);
