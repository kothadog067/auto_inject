#include <dd/log.h>

#include "../fopen.h"

void log_init(void) {
  // not implemented on Windows, probably not safe to do it during DllMain.
}

void log_shutdown(void) {
  // ditto
}
