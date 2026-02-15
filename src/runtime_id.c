#include <dd/crashtracker.h>
#include <dd/log.h>
#include <dd/runtime_id.h>
#include <dd/telemetry.h>
#include <dd/uuid.h>

static bool is_initialized = false;
static char runtime_id[37] = "00000000-0000-0000-0000-000000000000";

bool runtime_id_init(void) {
  if (is_initialized == true) {
    return true;
  }

  DD_STAGE(RUNTIME_ID_INIT);

  if (!generate_uuid(runtime_id)) {
    DD_LOG_ERROR("failed to generate runtime_id");
    TELEMETRY_INCR("inject.anomaly", "reason:runtime_id_generation_failed");
    return false;
  }

  is_initialized = true;
  DD_LOG_DEBUG("runtime ID: '%s'", get_runtime_id());
  return true;
}

const char *get_runtime_id(void) {
  return runtime_id;
}
