#include <dd/crashtracker.h>
#include <dd/log.h>
#include <dd/runtime_id.h>
#include <dd/telemetry.h>
#include <dd/uuid.h>

static char runtime_id[37] = "00000000-0000-0000-0000-000000000000";

void runtime_id_init(void) {
  DD_STAGE(RUNTIME_ID_INIT);

  if (!generate_uuid(runtime_id)) {
    DD_LOG_ERROR("failed to generate runtime_id");
    TELEMETRY_INCR("inject.anomaly", "reason:runtime_id_generation_failed");
    return;
  }
}

const char *get_runtime_id(void) {
  return runtime_id;
}
