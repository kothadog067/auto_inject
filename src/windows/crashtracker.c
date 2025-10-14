#include <dd/crashtracker.h>

void crashtracker_init() {
  DD_STAGE(CRASH_TRACKER_INIT);
}

void crashtracker_uninstall() {
  DD_STAGE(CRASH_TRACKER_UNINSTALL);
}
