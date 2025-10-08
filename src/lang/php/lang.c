// need to add copyright header!
#define _GNU_SOURCE

#include <assert.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <dd/arena.h>
#include <dd/arena_str.h>
#include <dd/attrs.h>
#include <dd/crashtracker.h>
#include <dd/envs_injector.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/platform.h>
#include <dd/strings.h>
#include <dd/telemetry.h>
#include <dd/version.h>

#include "php.h"

#define ENVS_ARENA_SIZE 65536  // 64KiB

#define ENV_PHP_INI_SCAN_DIR "PHP_INI_SCAN_DIR"

// Since at least PHP 4.0
EXTERN_WEAK int zend_startup_module(void *);

// Since PHP 7.0, still present in PHP 8.4
EXTERN_WEAK void *zend_get_call_trampoline_func(void *, void *, int);

// Since PHP 8.0, still present in PHP 8.4
EXTERN_WEAK void *zend_ce_stringable;

// Apache
EXTERN_WEAK const char *apr_version_string();

int php_match(void) {
  DD_STAGE(PHP_MATCH);

  return (zend_startup_module || apr_version_string) ? 1 : 0;
}

int php_get_version_string(char *out, size_t out_max_len) {
  DD_STAGE(PHP_GET_VERSION_STRING);

  if (&zend_ce_stringable) {
    strncpy_safer(out, "8", out_max_len);
  } else if (zend_get_call_trampoline_func) {
    strncpy_safer(out, "7", out_max_len);
  } else if (zend_startup_module) {
    strncpy_safer(out, "5", out_max_len);
  } else if (apr_version_string) {
    strncpy_safer(out, "0", out_max_len);  // Potentially PHP (e.g. apache2)
  } else {
    return 0;
  }

  return 1;
}

static const char *php_os_dir() {
  switch (platform_libc()) {
    case LIBC_GLIBC:
      return "/linux-gnu";

    case LIBC_MUSL:
      return "/linux-musl";
  }

  return NULL;
}

bool php_inject_ignore() {
  semver_t *semver = language_version_semver();
  if (!semver) {
    DD_LOG_ERROR("failed to parse PHP version");
    return false;
  }

  if (semver->major == 0) {
    DD_LOG_INFO("the process potentially uses PHP (e.g. apache2)");
  } else if (semver->major < 7) {
    DD_LOG_INFO("PHP 5 or older are not supported");
    return true;
  }

  switch (platform_libc()) {
    case LIBC_GLIBC:
      semver_t libc_version = platform_libc_version_semver();
      if (libc_version.major < 2 || (libc_version.major == 2 && libc_version.minor < 17)) {
        DD_LOG_WARNING(
            "PHP support requires glibc >= 2.17, got %s (%ld . %ld)", platform_libc_version(),
            libc_version.major, libc_version.minor
        );
        return true;
      }
      return false;

    case LIBC_MUSL:
      return false;
  }

  // Note: this is future-proof for other libc implementations.
  // But currently, we assume it's musl if we don't detect glibc.
  DD_LOG_WARNING("PHP support requires musl or glibc, got unknown libc");
  return true;
}

// This function is used to get the environment variables to inject the PHP SDK.
env_t *php_inject_envs(arena_t *arena, const char *package_path) {
  if (!arena || !package_path) {
    return NULL;
  }

  const char *os_dir = php_os_dir();
  if (!os_dir) {
    DD_LOG_ERROR("unknown libc");
    return NULL;
  }

  env_t *envs = NULL;
  if (!envs_merge(
          &envs, arena, ENV_PHP_INI_SCAN_DIR,
          arena_str_concat(arena, ":", package_path, os_dir, "/loader", NULL), "", ENV_APPEND, 0
      )) {
    DD_LOG_ERROR("failed to set PHP_INI_SCAN_DIR");
    return NULL;
  }

  if (!envs_add(&envs, arena, "DD_LOADER_PACKAGE_PATH", package_path)) {
    DD_LOG_ERROR("failed to set DD_LOADER_PACKAGE_PATH");
    return NULL;
  }

  return envs;
}

void php_inject() {
  DD_STAGE(PHP_INJECT);

  uint8_t envs_buffer[ENVS_ARENA_SIZE] = {0};
  arena_t envs_arena = arena_new(envs_buffer, sizeof(envs_buffer));
  env_t *envs = NULL;

  // PHP specific ignore rules
  if (php_inject_ignore()) {
    goto php_inject_end;  // Until we get rid of it, we must always call the go processor
  }

  char package_path_buf[PATH_MAX] = {0};
  char *package_path = language_package_path(
      package_path_buf, "datadog-apm-library-php", "version", (const char *[]){"php", NULL}
  );
  if (package_path) {
    envs = php_inject_envs(&envs_arena, package_path);
    if (!envs) {
      DD_LOG_ERROR("failed to get PHP environment variables");
      TELEMETRY_INCR("inject.anomaly", "reason:php_envs_error");
    }
  } else {
    DD_LOG_INFO("PHP package path not found");
  }

php_inject_end:
  envs_injector_inject(envs);
}

language_operations const php_operations = {
    .codename = "php",
    .get_version_string = php_get_version_string,
    .is_match = php_match,
    .inject = php_inject,
};
