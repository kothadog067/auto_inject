#pragma once

#include <errno.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>

#include <dd/os_compat.h>

typedef struct semver_version_s {
  size_t major;
  size_t minor;
  size_t patch;
  // we should consider if we want to try and extract these
  // char *metadata;
  // char *prerelease;
} semver_t;

// Does SemVer have a size limit on the version string?
// No, but use good judgment. A 255 character version string is probably overkill, for example.
// Also, specific systems may impose their own limits on the size of the string.
// https://semver.org/#does-semver-have-a-size-limit-on-the-version-string
#define VERSION_STRING_MAX 256
typedef struct version_tuple {
  bool init;
  semver_t semver;
  char string[VERSION_STRING_MAX];
} version_tuple_t;

/**
 * @brief Finds the end of a version string candidate by scanning until a terminator is found
 * or VERSION_STRING_MAX is reached.
 *
 * @param candidate_start Pointer to the start of the version string candidate
 * @param buffer_end Pointer to the end of the searchable buffer
 * @return const unsigned char* Pointer to the end of the version string candidate
 */
static inline const unsigned char *
find_version_candidate_end(const unsigned char *candidate_start, const unsigned char *buffer_end) {
  if (!candidate_start || !buffer_end || candidate_start >= buffer_end) {
    return candidate_start;
  }

  const unsigned char *candidate_end = candidate_start;
  const unsigned char *max_end = candidate_start + VERSION_STRING_MAX - 1;
  const unsigned char *safe_buffer_end = (buffer_end < max_end) ? buffer_end : max_end;

  while (candidate_end < safe_buffer_end && *candidate_end != '\0' && *candidate_end != ' ' &&
         *candidate_end != '\n' && *candidate_end != '\r') {
    candidate_end++;
  }

  return candidate_end;
}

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

#define INIT_VERSION_TO_ZERO(semver)                                                               \
  do {                                                                                             \
    semver->major = 0;                                                                             \
    semver->minor = 0;                                                                             \
    semver->patch = 0;                                                                             \
  } while (0)

#define SEMVER_NUM_BASE 10

static inline size_t get_next_ver(char **char_ptr) {
  errno = 0;
  char *endptr = NULL;
  size_t res = (size_t)strtol(*char_ptr, &endptr, SEMVER_NUM_BASE);
  if (errno != 0 || endptr == *char_ptr) {
    return SIZE_MAX;
  }

  *char_ptr = endptr;
  return res;
}

/**
 * @brief Parses a semantic version string into its components.
 *
 * This function is very flexible and handles partial versions and suffixes gracefully:
 *
 * Accepted formats:
 * - "X"     -> {major: X, minor: 0, patch: 0}  (e.g., "8" -> {8,0,0})
 * - "X.Y"   -> {major: X, minor: Y, patch: 0}  (e.g., "1.4" -> {1,4,0})
 * - "X.Y.Z" -> {major: X, minor: Y, patch: Z}  (e.g., "1.2.3" -> {1,2,3})
 *
 * Suffix handling:
 * - The function stops parsing at the first non-numeric character after a version component
 * - Suffixes and metadata are ignored (e.g., "1.2.3-beta" -> {1,2,3})
 * - Common separators like spaces, newlines, or dashes terminate parsing gracefully
 *
 * Zero versions:
 * - Zero is a valid version component (e.g., "0.9.0" -> {0,9,0})
 * - "0" alone is valid (e.g., "0" -> {0,0,0})
 *
 * Examples:
 * - "1.25.3"         -> {1,25,3}  ✓ returns true
 * - "2.0"            -> {2,0,0}   ✓ returns true
 * - "8"              -> {8,0,0}   ✓ returns true
 * - "1.2.3-beta"     -> {1,2,3}   ✓ returns true (stops at '-')
 * - "1.2.3\nUsage:"  -> {1,2,3}   ✓ returns true (stops at '\n')
 * - "0.9.0"          -> {0,9,0}   ✓ returns true (zero is valid)
 * - ""               -> {0,0,0}   ✗ returns false (empty string)
 * - "invalid"        -> {0,0,0}   ✗ returns false (no numeric start)
 * - NULL             -> {0,0,0}   ✗ returns false (null input)
 *
 * @param str The version string to parse (must be null-terminated)
 * @param out Output parameter for the parsed version (always initialized to {0,0,0})
 * @return true if at least the major version was successfully parsed, false otherwise
 */
static inline bool semver_from_string(const char *str, semver_t *out) {
  if (!out) {
    return false;
  }

  *out = (semver_t){0, 0, 0};

  if (!str) {
    return false;
  }
  char *version_ix = (char *)str;
  out->major = get_next_ver(&version_ix);
  if (out->major == SIZE_MAX) {
    *out = (semver_t){0, 0, 0};
    return false;
  }

  if (*version_ix != '.') {
    return true;  // got the Major
  }

  version_ix++;
  out->minor = get_next_ver(&version_ix);
  if (out->minor == SIZE_MAX) {
    return false;
  }

  if (*version_ix != '.') {
    return true;
  }

  version_ix++;
  out->patch = get_next_ver(&version_ix);
  if (out->patch == SIZE_MAX) {
    return false;
  }

  return true;
}

static inline int semver_to_string(char *out, size_t out_max_len, const semver_t *version) {
  if (out_max_len < 1 || !out || !version) {
    return 0;
  }
  snprintf(out, out_max_len, "%zd.%zd.%zd", version->major, version->minor, version->patch);
  return 1;
}
