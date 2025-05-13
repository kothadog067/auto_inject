#pragma once

#include <dd/env.h>
#include <dd/log_types.h>
#include <dd/platform_types.h>
#include <stdbool.h>

/**
 * @brief performs the global config initialization.
 *
 */
void config_init();

/**
 * @brief chereturns true when the injector is configured to attempt injection.
 *
 * @return true
 * @return false
 */
bool config_is_enabled();

/**
 * @brief returns true when the injector should emit telemetry.
 *
 * @return true
 * @return false
 */
bool config_telemetry_is_enabled();

/**
 * @brief returns the syslog identifier.
 *
 * @return const char*
 */
const char *config_log_syslog_ident();

/**
 * @brief returns the configured log sinks.
 *
 * @return log_sink
 */
log_sink config_log_sinks();

/**
 * @brief returns the configured log level.
 *
 * @return log_level
 */
log_level config_log_level();

/**
 * @brief returns the injection platform.
 * supported platforms are defined in #platform_injection_types enum.
 *
 * @return platform_injection_types
 */
platform_injection_types config_injection_platform();
