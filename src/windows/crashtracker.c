#include <dd/crashtracker.h>

void crashtracker_init(void) {
  DD_STAGE(CRASH_TRACKER_INIT);
}

void crashtracker_uninstall(void) {
  DD_STAGE(CRASH_TRACKER_UNINSTALL);
}
