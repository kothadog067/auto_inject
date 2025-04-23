// need to add copyright header!
#define _GNU_SOURCE
#include <stdbool.h>
#include <stdlib.h>
#include <string.h>
#include <strings.h>
#include "envar.h"

// Setters used by init to configure the global config object.
static void set_is_debug(void);
static void set_is_enabled(void);
static void set_telemetry_is_enabled(void);

typedef struct config {
  bool is_debug;
  bool is_enabled;
  bool is_telemetry_enabled;
} config;

config cfg;

void config_init(void) {
  set_is_debug();
  set_is_enabled();
  set_telemetry_is_enabled();
}

// get_is_debug returns true when the user has configured debug mode.
bool config_is_debug(void) {
  return cfg.is_debug;
}

// get_is_enabled returns true when the injector is configured to attempt injection.
bool config_is_enabled(void) {
  return cfg.is_enabled;
}

bool config_telemetry_is_enabled(void) {
  return cfg.is_telemetry_enabled;
}

static void set_is_debug(void) {
  GET_ENVAR_BOOL_OR_DEFAULT(cfg.is_debug, "DD_APM_INSTRUMENTATION_DEBUG", false);
}

static void set_is_enabled(void) {
  GET_ENVAR_BOOL_OR_DEFAULT(cfg.is_enabled, "DD_INSTRUMENT_SERVICE_WITH_APM", true);
}

static void set_telemetry_is_enabled(void) {
  GET_ENVAR_BOOL_OR_DEFAULT(cfg.is_telemetry_enabled, "DD_INSTRUMENTATION_TELEMETRY_ENABLED", true);
}
