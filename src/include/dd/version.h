#pragma once

#include <errno.h>
#include <stddef.h>
#include <stdio.h>
#include <stdlib.h>

typedef struct semver_version_s {
  long int major;
  long int minor;
  long int patch;
  char *metadata;
  char *prerelease;
} semver_t;

/**
 * @brief Will compare two semver_t versions
 *
 * @param a
 * @param b
 * @return int a > b -> 1 , a < b -> -1 , a == b -> 0
 */
static inline int semver_compare(const semver_t *a, semver_t *b) {
  // A.B.C ? X.Y.Z
  // A > X
  if (a->major > b->major) {
    return 1;
  }

  // A < X
  if (a->major < b->major) {
    return -1;
  }

  // A == X && B > Y
  if (a->minor > b->minor) {
    return 1;
  }

  // A == X && B < Y
  if (a->minor < b->minor) {
    return -1;
  }

  // A == X && B == Y && C > Z
  if (a->patch > b->patch) {
    return 1;
  }

  // A == X && B == Y && C < Z
  if (a->patch < b->patch) {
    return -1;
  }

  // A == X && B == Y && C == Z
  return 0;  // matching
}

static inline int compare_semver_Mmp(const semver_t *a, long int M, long int m, long int p) {
  semver_t b = {M, m, p, NULL, NULL};
  return semver_compare(a, &b);
}

#define INIT_VERSION_TO_ZERO(semver)                                                               \
  do {                                                                                             \
    semver->major = 0;                                                                             \
    semver->minor = 0;                                                                             \
    semver->patch = 0;                                                                             \
  } while (0)

#define SEMVER_NUM_BASE 10

// TODO(@natipirati): add a global logger and track errors!
#define get_next_ver(ver_pos, char_ptr)                                                            \
  do {                                                                                             \
    if (*char_ptr == '\0') {                                                                       \
      ver_pos = 0;                                                                                 \
      break;                                                                                       \
    }                                                                                              \
    errno = 0;                                                                                     \
    ver_pos = strtol(char_ptr, (char **)&char_ptr, SEMVER_NUM_BASE);                               \
    if (errno) {                                                                                   \
      return 0;                                                                                    \
    }                                                                                              \
    if (*char_ptr == '.') {                                                                        \
      char_ptr++;                                                                                  \
    }                                                                                              \
  } while (0)

static inline int semver_from_string(const char *str, semver_t *out) {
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
