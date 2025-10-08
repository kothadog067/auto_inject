#include <dd/crashtracker.h>
#include <dd/runtime_id.h>
#include <uuid/uuid.h>

static char runtime_id[37];

void runtime_id_init() {
  DD_STAGE(RUNTIME_ID_INIT);

  uuid_t bin_uuid;
  uuid_generate_random(bin_uuid);
  uuid_unparse_lower(bin_uuid, runtime_id);
}

const char *get_runtime_id() {
  return runtime_id;
}