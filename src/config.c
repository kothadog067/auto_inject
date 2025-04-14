#include <dd/config.h>
#include <stdlib.h>
#include <string.h>

config cfg;

// str should be null terminated
static int is_falsy(const char *str) {
  return strcmp(str, "false") == 0 || strcmp(str, "FALSE") == 0 || strcmp(str, "0") == 0 ||
         strcmp(str, "n") == 0 || strcmp(str, "N") == 0;
}

void config_init() {
  const char *debug_env = getenv("DD_APM_INSTRUMENTATION_DEBUG");
  cfg.is_debug = debug_env != NULL && !is_falsy(debug_env);

  const char *enabled_env = getenv("DD_INSTRUMENT_SERVICE_WITH_APM");
  cfg.is_enabled = enabled_env == NULL || !is_falsy(enabled_env);
}
