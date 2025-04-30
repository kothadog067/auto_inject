/** @ingroup modules
 * @file
 * @brief The configuration module provides access to global configuration for the
 *   injector.
 */

#pragma once

#include <dd/log_types.h>
#include <stdbool.h>

// config_init performs the global config initialization.
void config_init();

// config_is_enabled returns true when the injector is configured to attempt injection.
bool config_is_enabled();

// config_telemetry_is_enabled() returns true when the injector should emit telemetry.
bool config_telemetry_is_enabled();

// config_log_syslog_ident returns the syslog identifier.
const char *config_log_syslog_ident();

// config_log_sinks returns the configured log sinks.
log_sink config_log_sinks();

// config_log_level returns the configured log level.
log_level config_log_level();
