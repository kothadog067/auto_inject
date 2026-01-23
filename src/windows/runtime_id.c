#include <dd/crashtracker.h>

static char runtime_id[37] = "00000000-0000-0000-0000-000000000000";

void runtime_id_init(void) {
  DD_STAGE(RUNTIME_ID_INIT);
}

// TODO(luc): generate a runtime id for Windows
const char *get_runtime_id(void) {
  return runtime_id;
}
