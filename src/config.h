#pragma once

// Setters used by init to configure the global config object.
static void set_is_debug();
static void set_is_enabled();

// str should be null terminated
static int is_falsy(const char *str);
static void set_log_sinks();
static void set_log_syslog_ident();
static void set_log_level();

#define DD_APM_INSTRUMENTATION_OUTPUT_PATHS_ENV "DD_APM_INSTRUMENTATION_OUTPUT_PATHS"
#define IS_DEBUG_ENV "DD_APM_INSTRUMENTATION_DEBUG"
