#pragma once

#include <stddef.h>

#include <dd/attrs.h>
#include <dd/version.h>

typedef struct language_operations {
  int (*is_match)();
  int (*get_version_semver)(semver_t *);
  // get_version_string must copy the version string into the char* of size size_t
  int (*get_version_string)(char *out, size_t out_len);
  const char *codename;  // Static string containing the language name: "jvm",
                         // "php", "nodejs", "dotnet", "python"
} language_operations;

void init_language();
const language_operations *language_detected();
const char *language_name();
const char *language_version();
