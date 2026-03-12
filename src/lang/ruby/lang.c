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
#include <dd/process.h>
#include <dd/strings.h>
#include <dd/workload_selection.h>

#include "ruby.h"

#define ENVS_ARENA_SIZE 65536  // 64KiB
#define RUBY_PKG_NAME "datadog-apm-library-ruby"

static version_tuple_t version = {.init = false};

EXTERN_WEAK const char ruby_version[];

bool ruby_match(void) {
  DD_STAGE(RUBY_MATCH);

  return ruby_version;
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
      package_path_buf, RUBY_PKG_NAME, "version", (const char *[]){ruby_operations.codename, NULL}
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

static const char *ruby_get_requirements_path(void) {
  char package_path_buf[PATH_MAX] = {0};
  char *package_path = language_package_path(
      package_path_buf, RUBY_PKG_NAME, "version", (const char *[]){ruby_operations.codename, NULL}
  );
  return language_resolve_requirements_path(package_path, ruby_operations.codename);
}

static void ruby_version_extract(void) {
  version.init = true;

  if (ruby_version != NULL) {
    strncpy_safer(version.string, ruby_version, VERSION_STRING_MAX);
    semver_from_string(ruby_version, &version.semver);
  }
}

const version_tuple_t *ruby_get_version(void) {
  DD_STAGE(RUBY_GET_VERSION_STRING);

  if (!version.init) {
    ruby_version_extract();
  }

  return &version;
}

static int ruby_populate_evaluators(void) {
  // TODO: set the entrypoint file
  // wls_set_language_entrypoint_file();
  return 0;
}

language_operations const ruby_operations = {
    .codename = "ruby",
    .get_version = ruby_get_version,
    .is_match = ruby_match,
    .inject = ruby_inject,
    .update_workload_selection = ruby_populate_evaluators,
    .get_requirements_path = ruby_get_requirements_path,
};
