#include <stdbool.h>

#include <dd/crashtracker.h>

static char runtime_id[37] = "00000000-0000-0000-0000-000000000000";

bool runtime_id_init() {
  DD_STAGE(RUNTIME_ID_INIT);
  return true;
}

// TODO(luc): generate a runtime id for Windows
const char *get_runtime_id() {
  return runtime_id;
}
