#include "config.h"
#include <dd/config.h>
#include <stdlib.h>
#include <string.h>
#include <dd/config.h>

#include "envar.h"

#include <stdbool.h>

typedef struct config {
  bool is_debug;
  bool is_enabled;
  const char *log_syslog_ident;
  log_sink_t log_sinks;
  log_level_t log_level;
} config;

config cfg;

void config_init() {
  set_is_debug();
  set_is_enabled();
  set_log_level();
  set_log_sinks();
  set_log_syslog_ident();
}

// get_is_debug returns true when the user has configured debug mode.
bool config_is_debug() {
  return cfg.is_debug;
}

// get_is_enabled returns true when the injector is configured to attempt injection.
bool config_is_enabled() {
  return cfg.is_enabled;
}

static void set_is_debug() {
    GET_ENVAR_BOOL_OR_DEFAULT(cfg.is_debug, IS_DEBUG_ENV, false);
}

static void set_is_enabled() {
  const char *enabled_env = getenv("DD_INSTRUMENT_SERVICE_WITH_APM");
  cfg.is_enabled = enabled_env == NULL || !is_falsy(enabled_env);
}

// str should be null terminated
static int is_falsy(const char *str) {
  return strcmp(str, "false") == 0 || strcmp(str, "FALSE") == 0 || strcmp(str, "0") == 0 ||
         strcmp(str, "n") == 0 || strcmp(str, "N") == 0;
}

static void set_log_syslog_ident() {
  GET_ENVAR_STRING_OR_DEFAULT(cfg.log_syslog_ident, LOG_SYSLOG_IDENT_ENV, LOG_SYSLOG_IDENT_DEFAULT);
}

const char *get_log_syslog_ident() {
  return cfg.log_syslog_ident;
}

static void set_log_sinks() {
  GET_ENVAR_UINT_OR_DEFAULT(cfg.log_sinks, LOG_SINKS_ENV, LOG_SINK_DEFAULT);
}

static void set_log_level() {
    const char* log_level;
    // if debug is enabled (backward compatability
    if (cfg.is_debug) {
        GET_ENVAR_STRING_OR_DEFAULT(log_level, LOG_LEVEL_ENV, "");
    } else {
        GET_ENVAR_STRING_OR_DEFAULT(log_level, LOG_LEVEL_ENV, "");
    }

    cfg.log_level = log_level_from_string(log_level);
}

unsigned int get_log_sinks() {
    return cfg.log_sinks;
}

log_level_t get_log_level() {
    return cfg.log_level;
}
