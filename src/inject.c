#include "inject.h"
#include <dd/inject.h>

#include <stdarg.h>
#include <stdio.h>
#include <string.h>

static inject_result_t current_inject_result = INJECT_RESULT_UNKNOWN;
static inject_result_class_t current_inject_result_class = INJECTION_RESULT_CLASS_UNKNOWN;
static char current_inject_result_reason[MAX_REASON_LENGTH];

inject_result_t inject_result() {
  return current_inject_result;
}

void inject_result_set(
    inject_result_t inject_result,
    inject_result_class_t result_class,
    const char *format,
    ...
) {
  current_inject_result = inject_result;
  current_inject_result_class = result_class;

  va_list args;
  va_start(args, format);
  vsnprintf(current_inject_result_reason, MAX_REASON_LENGTH, format, args);
  va_end(args);
}

inject_result_class_t inject_result_class() {
  return current_inject_result_class;
}

const char *inject_result_reason() {
  return current_inject_result_reason;
}