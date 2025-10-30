// need to add copyright header!
#define _GNU_SOURCE

#include <assert.h>
#include <dd/arena_str.h>
#include <dd/log.h>
#include <dd/telemetry.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <dd/crashtracker.h>
#include <dd/languages.h>

#include "ruby.h"

#define ENVS_ARENA_SIZE 65536  // 64KiB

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

env_t *ruby_inject_envs(arena_t *arena, const char *package_path) {
  if (!arena || !package_path) {
    return NULL;
  }

  const char *possible_locations[] = {"auto_inject", "host_inject"};
  bool found = false;
  char *path = NULL;
  env_t *envs = NULL;

  for (size_t i = 0; i < ARRAY_LENGTH(possible_locations); i++) {
    path = arena_str_concat(arena, package_path, "/", possible_locations[i], NULL);
    const char *ruby_inject_file = arena_str_concat(arena, path, ".rb", NULL);
    if (ruby_inject_file && access(ruby_inject_file, R_OK) == 0) {
      found = true;
      break;
    }
  }

  if (!found) {
    DD_LOG_ERROR("could not find ruby inject file in root=%s", package_path);
    return NULL;
  }

  char *env_value = arena_str_concat(arena, "-r", path, NULL);
  if (!envs_merge(&envs, arena, "RUBYOPT", env_value, " ", ENV_PREPEND, 0)) {
    DD_LOG_ERROR("failed to set RUBYOPT");
    return NULL;
  }

  return envs;
}

void ruby_inject() {
  DD_STAGE(RUBY_INJECT);

  uint8_t envs_buffer[ENVS_ARENA_SIZE] = {0};
  arena_t envs_arena = arena_new(envs_buffer, sizeof(envs_buffer));
  env_t *envs = NULL;

  char package_path_buf[PATH_MAX] = {0};
  char *package_path = language_package_path(
      package_path_buf, "datadog-apm-library-ruby", "version", (const char *[]){"ruby", NULL}
  );

  if (!package_path) {
    DD_LOG_INFO("ruby package path not found");
    goto ruby_inject_end;
  }

  envs = ruby_inject_envs(&envs_arena, package_path);

  if (!envs) {
    DD_LOG_ERROR("failed to get ruby environment variables");
    TELEMETRY_INCR("inject.anomaly", "reason:ruby_envs_error");
  }

ruby_inject_end:
  envs_injector_inject(envs);
}

language_operations const ruby_operations = {
    .codename = "ruby",
    .get_version_semver = ruby_semver,
    .get_version_string = ruby_version_string,
    .is_match = ruby_match,
    .inject = ruby_inject,
};
