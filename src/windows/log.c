#include <dd/log.h>

#include "../fopen.h"

bool log_init(void) {
  // not implemented on Windows, probably not safe to do it during DllMain.
  return true;
}

bool log_shutdown(void) {
  // ditto
  return true;
}
