#pragma once

#ifdef RUNNING_TESTS
// override or mock some declarations, e.g.:
#define static_for_release extern
#else
#define static_for_release static
#endif

// Setters used by init to configure the global config object.
static_for_release void set_is_enabled();

// str should be null terminated
static_for_release int is_falsy(const char *str);
static_for_release void set_log_sinks();
static_for_release void set_log_syslog_ident();
static_for_release void set_log_level();

#define IS_DEBUG_ENV "DD_APM_INSTRUMENTATION_DEBUG"
