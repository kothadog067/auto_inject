#include <dd/paths.h>
#include "install_paths.h"

#include <stdio.h>
#include <string.h>

#include <windows.h>

static char buffer[MAX_PATH] = {0};

const char *install_path(void) {
  return get_datadog_path();
}

const char *telemetry_forwarder_path(void) {
  static const char forwarder_path[] =
      "Installer\\packages\\datadog-apm-inject\\stable\\bin\\telemetry_forwarder.exe";

  const char *dd_dir = install_path();
  const size_t len_dd_dir = strlen(dd_dir);
  if (len_dd_dir + sizeof(forwarder_path) >= sizeof(buffer)) {
    return NULL;
  }

  snprintf(buffer, sizeof(buffer), "%s\\%s", dd_dir, forwarder_path);
  return buffer;
}
