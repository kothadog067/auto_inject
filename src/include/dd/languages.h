#pragma once

#include <errno.h>
#include <stddef.h>
#include <stdio.h>
#include <stdlib.h>

#include <dd/attrs.h>
#include <dd/version.h>

// Implements a shim for strncpy_s which is C11
// This function aways terminates dst with a null char.
// Copies src to dst. If the end of src is reached before n chars, stops copying
static inline void strncpy_s(char *dst, const char *src, size_t n) {
  if (n > 0) {
    size_t i = 0;
    while (i < n && src[i]) {
      dst[i] = src[i];
      i++;
    }
    if (i == n) {
      dst[n - 1] = '\0';
    } else {
      dst[i] = '\0';
    }
  }
}

#define SEMVER_NUM_BASE 10

// TODO(@natipirati): add a global logger and track errors!
#define get_next_ver(ver_pos, char_ptr)                                                            \
  do {                                                                                             \
    errno = 0;                                                                                     \
    ver_pos = strtol(char_ptr, (char **)&char_ptr, SEMVER_NUM_BASE);                               \
    if (!char_ptr++ || errno) {                                                                    \
      return 0;                                                                                    \
    }                                                                                              \
  } while (0)

static inline int parse_semver_string(const char *str, semver_t *out) {
  if (!str || !out) {
    return 0;
  }
  get_next_ver(out->major, str);

  get_next_ver(out->minor, str);

  get_next_ver(out->patch, str);

  return 1;
}

static inline int semver_to_string(char *out, size_t out_max_len, const semver_t *version) {
  if (out_max_len < 1 || !out || !version) {
    return 0;
  }
  snprintf(out, out_max_len, "%ld.%ld.%ld", version->major, version->minor, version->patch);
  return 1;
}

typedef struct language_operations {
  int (*entry_point_path_exists)(void
  );  // check if the language specific entry point file exists on disk (if not bail injection)
  int (*is_match)(void);
  int (*get_version_semver)(semver_t *);
  // get_version_string must copy the version string into the char* of size size_t
  int (*get_version_string)(char *out, size_t out_len);
  const char *codename;  // Static string containing the language name: "jvm",
                         // "php", "nodejs", "dotnet", "python"
} language_operations;
