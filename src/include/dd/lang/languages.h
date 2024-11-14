#pragma once

#include "version.h"

typedef struct language_operations {
  error_codes (*inject)(void);
  error_codes (*is_match)(void);
  error_codes (*get_version)(semver_t *);
  const char **error_strings;
  const char *name;
} language_operations;
