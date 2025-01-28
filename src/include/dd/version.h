#pragma once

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
