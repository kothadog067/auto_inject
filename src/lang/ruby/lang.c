// need to add copyright header!
#define _GNU_SOURCE

#include <assert.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <dd/crashtracker.h>
#include <dd/languages.h>

#include "ruby.h"

EXTERN_WEAK const char ruby_version[];

int ruby_semver(semver_t *out) {
  if (ruby_version == NULL) {
    return 0;
  }

  return semver_from_string(ruby_version, out);
}

int ruby_version_string(char *out, size_t len) {
  DD_STAGE(RUBY_GET_VERSION_STRING);

  semver_t v;

  if (len < 1 || !out || !ruby_semver(&v)) {
    return 0;
  }

  return semver_to_string(out, len, &v);
}

int ruby_match(void) {
  DD_STAGE(RUBY_MATCH);

  return (&ruby_version) ? 1 : 0;
}

language_operations const ruby_operations = {
    .codename = "ruby",
    .get_version_semver = ruby_semver,
    .get_version_string = ruby_version_string,
    .is_match = ruby_match,
    .inject = envs_injector_inject_using_go,
};
