#include <windows.h>

#include <dd/inject.h>
#include <dd/languages.h>
#include <dd/telemetry.h>

#include "python.h"

bool python_match(void) {
  return true;
}

void python_inject(void) {
  TELEMETRY_INCR("inject.success");
}

language_operations const python_operations = {
    .codename = "python",
    .is_match = python_match,
    .inject = python_inject
};
