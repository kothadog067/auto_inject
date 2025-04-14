#include "config.h"
#include <dd/config.h>
#include <stdlib.h>
#include <string.h>

typedef struct config {
  bool is_debug;
  bool is_enabled;
} config;

config cfg;

void config_init(void) {
  set_is_debug();
  set_is_enabled();
}

// get_is_debug returns true when the user has configured debug mode.
bool config_is_debug(void) {
  return cfg.is_debug;
}

// get_is_enabled returns true when the injector is configured to attempt injection.
bool config_is_enabled(void) {
  return cfg.is_enabled;
}

static void set_is_debug(void) {
  const char *debug_env = getenv("DD_APM_INSTRUMENTATION_DEBUG");
  cfg.is_debug = debug_env != NULL && !is_falsy(debug_env);
}

static void set_is_enabled(void) {
  const char *enabled_env = getenv("DD_INSTRUMENT_SERVICE_WITH_APM");
  cfg.is_enabled = enabled_env == NULL || !is_falsy(enabled_env);
}

// str should be null terminated
static int is_falsy(const char *str) {
  return strcmp(str, "false") == 0 || strcmp(str, "FALSE") == 0 || strcmp(str, "0") == 0 ||
         strcmp(str, "n") == 0 || strcmp(str, "N") == 0;
}
