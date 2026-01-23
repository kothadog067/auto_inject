#include <dd/crashtracker.h>

#define DEFINE_STRING(name, str) str,
static const char *dd_stage_names[] = {DD_STAGE_LIST(DEFINE_STRING)};

static dd_stage stage = DD_STAGE_UNINITIALIZED;

const char *crashtracker_get_stage_name(void) {
  return dd_stage_names[stage];
}

void crashtracker_set_stage(dd_stage new_stage) {
  stage = new_stage;
}
