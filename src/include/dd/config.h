#pragma once

#include <dd/config.h>
#include <dd/log_types.h>
#include <stdbool.h>

// Perform the global config initialization.
void config_init();

// get_is_debug returns true when the user has configured debug mode.
bool config_is_debug();

// get_is_enabled returns true when the injector is configured to attempt injection.
bool config_is_enabled();

// config_log_syslog_ident returns the syslog identifier.
const char *config_log_syslog_ident();

// config_log_sinks returns the configured log sinks.
log_sink config_log_sinks();

// config_log_level returns the configured log level.
log_level config_log_level();
