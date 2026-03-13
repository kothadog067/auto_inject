// need to add copyright header!
#define _GNU_SOURCE
#include "configuration.h"
#include <dd/configuration.h>
#include <dd/crashtracker.h>
#include <dd/log.h>
#include <dd/log_types.h>
#include <dd/os_compat.h>
#include <stdbool.h>
#include <stdlib.h>
#include <string.h>
#include "envar.h"
#include "strings.h"

// Setters used by init to configure the global config object.
static void set_is_enabled(void);
static void set_telemetry_is_enabled(void);
static void set_log_level(void);
static void set_log_sinks(void);
static void set_platform(void);
static void set_new_injection_mode(void);
static void set_crashtracker_is_enabled(void);
static void set_is_inject_forced(void);

typedef struct config {
  bool is_enabled;
  const char *log_syslog_ident;
  log_sink log_sinks;
  log_level log_level;
  bool is_telemetry_enabled;
  bool is_crashtracker_enabled;
  platform_injection_types injection_platform;

  // Internal and temporary.
  // This flag can be set to inject the process with the environment variables computed by the C
  // code, rather than those provided by the Go process.
  bool new_injection_mode;

  bool is_inject_forced;
} config;

config cfg = {
    .log_sinks = LOG_SINK_DEFAULT,
    .log_level = LOG_LEVEL_DEFAULT,
    .log_syslog_ident = LOG_SYSLOG_IDENT, /* this is set in the Makefile */
    .injection_platform = PLATFORM_DEFAULT,
    .new_injection_mode = true,
    .is_crashtracker_enabled = true,
};

config cfg;

void config_init(void) {
  DD_STAGE(CONFIG_INIT);

  set_is_enabled();
  set_telemetry_is_enabled();
  set_log_level();
  set_log_sinks();
  set_platform();
  set_new_injection_mode();
  set_crashtracker_is_enabled();
  set_is_inject_forced();
}

bool config_telemetry_is_enabled(void) {
  return cfg.is_telemetry_enabled;
}

static void set_platform(void) {
  const char *type = NULL;
  GET_ENVAR_STRING(type, DD_PLATFORM_HOST_ENV);

  if (type != NULL) {
    if (strncasecmp(type, DOCKER_STR, sizeof(DOCKER_STR)) == 0) {
      cfg.injection_platform = PLATFORM_DOCKER;
    } else if (strncasecmp(type, K8S_STR, sizeof(K8S_STR)) == 0) {
      cfg.injection_platform = PLATFORM_K8S;
    }
    return;
  }

  cfg.injection_platform = PLATFORM_DEFAULT;
}

platform_injection_types config_injection_platform(void) {
  return cfg.injection_platform;
}

const char *config_injection_platform_str(void) {
  switch (config_injection_platform()) {
    case PLATFORM_DOCKER:
      return DOCKER_STR;
    case PLATFORM_K8S:
      return K8S_STR;
    case PLATFORM_HOST:
      return HOST_STR;
    default:
      return DEFAULT_STR;
  }
}

static void set_new_injection_mode(void) {
  GET_ENVAR_BOOL_OR_DEFAULT(cfg.new_injection_mode, "DD_NEW_INJECTION_MODE", true);
}

bool config_new_injection_mode(void) {
  return cfg.new_injection_mode;
}

static void set_is_inject_forced(void) {
  GET_ENVAR_BOOL_OR_DEFAULT(cfg.is_inject_forced, "DD_INJECT_FORCE", false);
  if (cfg.is_inject_forced) {
    DD_LOG_DEBUG("DD_INJECT_FORCE set, forcing injection");
  }
}

bool config_is_inject_forced(void) {
  return cfg.is_inject_forced;
}

static void set_is_enabled(void) {
  GET_ENVAR_BOOL_OR_DEFAULT(cfg.is_enabled, "DD_INSTRUMENT_SERVICE_WITH_APM", true);
}

static void set_telemetry_is_enabled(void) {
  GET_ENVAR_BOOL_OR_DEFAULT(cfg.is_telemetry_enabled, "DD_INSTRUMENTATION_TELEMETRY_ENABLED", true);
}

const char *config_log_syslog_ident(void) {
  return cfg.log_syslog_ident;
}

/**
 * @brief Set the log sinks object
 *
 * if LOG_SINK_PATH_ENV is set we will use it.
 * Otherwise we will use LOG_SINKS_ENV - which supports multiple sinks using bitwise flags.
 *
 */
static void set_log_sinks(void) {
  log_sink sinks = LOG_SINK_UNKNOWN;
  // first check if the user has explicitly set log sinks
  const char *log_output_path_compat = NULL;
  GET_ENVAR_STRING(log_output_path_compat, LOG_SINKS_ENV);

  if (log_output_path_compat) {
    // if the user has set a log output path, we will use it
    sinks = parse_log_sink_from_environment_variable(log_output_path_compat);
  }

  if (sinks != LOG_SINK_UNKNOWN) {
    cfg.log_sinks = sinks;
    return;
  }

  // next if they didn't set or it's corrupted (UNKNOWN) we'll try to pickup from the fallback
  //
  GET_ENVAR_STRING_OR_DEFAULT(log_output_path_compat, LOG_SINK_PATH_ENV, NULL);
  if (log_output_path_compat) {
    sinks = parse_log_sink_from_environment_variable(log_output_path_compat);
  }

  if (sinks != LOG_SINK_UNKNOWN) {
    cfg.log_sinks = sinks;
    return;
  }

  // we will now try to see if the user has set a log level
  // using the old environment variable "DD_APM_INSTRUMENTATION_DEBUG"
  bool is_debug;
  GET_ENVAR_BOOL_OR_DEFAULT(is_debug, IS_DEBUG_ENV, false);
  if (is_debug) {
    cfg.log_sinks = LOG_SINK_STDERR;
    return;
  }
  // otherwise, use the default log sink (no-op)
}

// get_is_enabled returns true when the injector is configured to attempt injection.
bool config_is_enabled(void) {
  return cfg.is_enabled;
}

static void set_log_level(void) {
  // first check if the user has explicitly set a log level
  const char *loglevel = NULL;
  GET_ENVAR_STRING(loglevel, LOG_LEVEL_ENV);
  if (loglevel) {
    cfg.log_level = log_level_from_string(loglevel);
    return;
  }

  // if the user has not set a log level, check if debug is enabled
  // for backward compatibility, check if the user has set a log level
  // using the old environment variable "DD_APM_INSTRUMENTATION_DEBUG"
  // if old environment variable is enabled, we will use the DEBUG log level
  bool is_debug;
  GET_ENVAR_BOOL_OR_DEFAULT(is_debug, IS_DEBUG_ENV, false);
  if (is_debug) {
    cfg.log_level = LOG_DEBUG;
    return;
  }

  // otherwise, use the default log level (no-op)
}

log_sink config_log_sinks(void) {
  return cfg.log_sinks;
}

log_level config_log_level(void) {
  return cfg.log_level;
}

bool config_is_debug(void) {
  return cfg.log_level >= LOG_DEBUG;
}

static void set_crashtracker_is_enabled(void) {
  GET_ENVAR_BOOL_OR_DEFAULT(cfg.is_crashtracker_enabled, "DD_CRASHTRACKING_ENABLED", true);
}

bool config_is_crashtracker_enabled(void) {
  return cfg.is_crashtracker_enabled;
}
