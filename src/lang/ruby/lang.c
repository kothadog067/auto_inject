// need to add copyright header!
#define _GNU_SOURCE

#include <assert.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <dd/languages.h>

#include "consts.h"
#include "ruby.h"

EXTERN_WEAK const char ruby_version[];

int ruby_semver(semver_t *out) {
  if (ruby_version == NULL) {
    return 0;
  }

  return parse_semver_string(ruby_version, out);
}

int ruby_version_string(char *out, size_t len) {
  semver_t v;

  if (len < 1 || !out || !ruby_semver(&v)) {
    return 0;
  }

  return semver_to_string(out, len, &v);
}

int ruby_match(void) {
  return (&ruby_version) ? 1 : 0;
}

int ruby_entry_point_path_exists(void) {
  if (is_k8s()) {
    return verify_file_exist(ruby_entry_point_k8s);
  } else {
    return verify_file_exist(ruby_entry_point_other);
  }
}

language_operations const ruby_operations = {
    .codename = "ruby",
    .entry_point_path_exists = ruby_entry_point_path_exists,
    .get_version_semver = ruby_semver,
    .get_version_string = ruby_version_string,
    .is_match = ruby_match
};
