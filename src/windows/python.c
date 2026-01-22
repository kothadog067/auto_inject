#include <windows.h>

#include <dd/inject.h>
#include <dd/languages.h>
#include <dd/telemetry.h>

#include "python.h"

bool python_match(void) {
  return true;
}

bool python_inject(void) {
  TELEMETRY_INCR("inject.success");
  return true;
}

language_operations const python_operations = {
    .codename = "python",
    .is_match = python_match,
    .inject = python_inject
};
