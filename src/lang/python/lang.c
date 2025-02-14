// need to add copyright header!
#define _GNU_SOURCE

#include <assert.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <dd/languages.h>

#include "consts.h"
#include "python.h"

/*
----------------------------------
1  |  1-8   PY_MAJOR_VERSION  0x03
----------------------------------
2  |  9-16  PY_MINOR_VERSION  0x04
----------------------------------
3  |  17-24 PY_MICRO_VERSION  0x01
----------------------------------
   |  25-28 PY_RELEASE_LEVEL  0xA
4  |
   |  29-32 PY_RELEASE_SERIAL 0x2
----------------------------------
Thus 3.4.1a2 is hexversion 0x030401a2 and 3.10.0 is hexversion 0x030a00f0.
*/
// Part of the Stable ABI since version 3.11.
EXTERN_WEAK const unsigned long Py_Version;
#define MAJOR_POS 3 * 8
#define MINOR_POS 2 * 8
#define PATCH_POS 1 * 8

#define PYTHON_MAX_VERSION_LENGTH 20

// Stable API
// "3.0a5+ (py3k:63103M, May 12 2008, 00:53:55) \n[GCC 4.2.3]"
EXTERN_WEAK const char *Py_GetVersion(void);

/**
 * @brief Try to exploit the linker\loader to find a symbol that is
 * 'unique[ish]' to python
 */
int python_match(void) {
  return (&Py_Version || Py_GetVersion) ? 1 : 0;
}

static inline int Py_Version_to_semver_t(semver_t *python_version_out) {
  if (!python_match()) {
    return 0;
  }
  python_version_out->major = (Py_Version >> MAJOR_POS) & 0xff;
  python_version_out->minor = (Py_Version >> MINOR_POS) & 0xff;
  python_version_out->patch = (Py_Version >> PATCH_POS) & 0xff;
  return 1;
}

static inline int Py_GetVersion_to_semver_t(semver_t *python_version_out) {
  if (!python_match()) {
    return 0;
  }
  char *python_version_ptr = strdup(Py_GetVersion());

  int res = parse_semver_string(python_version_ptr, python_version_out);
  free(python_version_ptr);
  return res;
}

int python_get_version(semver_t *python_version_out) {
  if (&Py_Version) {
    return Py_Version_to_semver_t(python_version_out);
  }

  if (Py_GetVersion) {
    return Py_GetVersion_to_semver_t(python_version_out);
  }

  return 0;
}

int python_get_version_string(char *out, size_t out_max_len) {
  semver_t python_version;

  if (out_max_len < 1 || !out || !python_get_version(&python_version)) {
    return 0;
  }

  return semver_to_string(out, out_max_len, &python_version);
}

int python_entry_point_path_exists(void) {
  if (is_k8s()) {
    return verify_file_exist(python_entry_point_k8s);
  } else {
    return verify_file_exist(python_entry_point_other);
  }
}

language_operations const python_operations = {
    .codename = "python",
    .entry_point_path_exists = python_entry_point_path_exists,
    .get_version_semver = python_get_version,
    .get_version_string = python_get_version_string,
    .is_match = python_match
};
