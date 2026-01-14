#include <dd/paths.h>

#ifndef INSTALL_PATH
#error "INSTALL_PATH is not set."
#endif

const char *install_path(void) {
  return INSTALL_PATH;
}

const char *telemetry_forwarder_path(void) {
  return INSTALL_PATH "/inject/process";
}
