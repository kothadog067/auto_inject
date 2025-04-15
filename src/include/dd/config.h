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

const char* get_log_syslog_ident();
log_sink_t get_log_sinks();
log_level_t get_log_level();

#define IS_DEBUG_ENV "DD_APM_INSTRUMENTATION_DEBUG"
