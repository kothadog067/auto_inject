#include "config.h"
#include <dd/config.h>
#include <stdlib.h>
#include <string.h>

#include "envar.h"

#include <stdbool.h>

typedef struct config {
  bool is_debug;
  bool is_enabled;
  const char *log_syslog_ident;
  log_sink log_sinks;
  log_level log_level;
} config;

config cfg = {
    .log_sinks = LOG_SINK_DEFAULT,
    .log_level = LOG_LEVEL_DEFAULT,
    .log_syslog_ident = LOG_SYSLOG_IDENT_DEFAULT,
};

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

const char *config_log_syslog_ident() {
  return cfg.log_syslog_ident;
}

/**
 * @brief Set the log sinks object
 *
 * if LOG_SINK_PATH is set we will use it.
 * Otherwise we will use LOG_SINKS_ENV - which supports multiple sinks using bitwise flags.
 *
 */
static void set_log_sinks() {
  const char *log_output_path_compat;
  GET_ENVAR_STRING_OR_DEFAULT(
      log_output_path_compat, LOG_SINK_PATH, NULL
  );
  log_sink logsinks = 0;
  if (log_output_path_compat) {
    logsinks |= log_sink_from_string(log_output_path_compat);
  } else {
    log_sink logsink = 0;
    GET_ENVAR_UINT_OR_DEFAULT(logsink, LOG_SINKS_ENV, LOG_SINK_DEFAULT);
    logsinks |= logsink;
  }

  
}

static void set_log_level() {
  const char *loglevel;
  // if debug is enabled (backward compatability)
  if (cfg.is_debug) {
    GET_ENVAR_STRING_OR_DEFAULT(loglevel, LOG_LEVEL_ENV, "");
  } else {
    GET_ENVAR_STRING_OR_DEFAULT(loglevel, LOG_LEVEL_ENV, "");
  }

  cfg.log_level = log_level_from_string(loglevel);
}

log_sink config_log_sinks() {
  return cfg.log_sinks;
}

log_level config_log_level() {
  return cfg.log_level;
}
