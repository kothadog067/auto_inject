/** @ingroup modules
 * @file
 * @brief [REFACTOR] The version module provides basic semantic version utilities to
 *   enable language version detection. This should be merged into the languages
 *   module.
 *
 * The primary struct for version comparison is semver_t, which should be contstructed
 * with major, minor, and patch version numbers. These can then be compared using
 * \ref semver_compare or \ref compare_semver_Mmp
 */

#pragma once

/**
 * @brief semver_t contains a semantic version number.
 */
typedef struct semver_version_s {
  long int major;
  long int minor;
  long int patch;
  char *metadata; // metadata is unused.
  char *prerelease; // prerelease is unused.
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

/**
 * @brief Like \ref semver_compare, but useful for comparing against static versions without having to create a \ref semver_t object.
 *
 * @param a semver to compare
 * @param M major version to compare a against 
 * @param m minor version to compare a against
 * @param p patch version to compare a against
 * @return semver_compare(a, semver_t{M, m, p})
 */
static inline int compare_semver_Mmp(const semver_t *a, long int M, long int m, long int p) {
  semver_t b = {M, m, p};
  return semver_compare(a, &b);
}

/**
 * @hideinitializer
 * INIT_VERSION_TO_ZERO initializes a semver_t instance, zeroing all fields.
 */
#define INIT_VERSION_TO_ZERO(semver)                                                               \
  do {                                                                                             \
    semver->major = 0;                                                                             \
    semver->minor = 0;                                                                             \
    semver->patch = 0;                                                                             \
  } while (0)
