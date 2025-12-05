#include <io.h>
#include <stdarg.h>
#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <windows.h>

#include <dd/inject.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/strings.h>
#include <dd/version.h>

#include "dotnet.h"
#include "java.h"

#define SDK_VERSION_MAX_LEN 127
#define VERSION_STRING_PATTERN "MMM.bbb.ppp"

// TODO: fetch this from the registry
// Package path constants for Windows
#define DATADOG_OCI_PACKAGES_PATH "C:\\ProgramData\\Datadog\\Installer\\packages"

const language_operations *detected_language = NULL;
static char lang_version[sizeof(VERSION_STRING_PATTERN)] = {0};
static char sdk_version[SDK_VERSION_MAX_LEN + 1] = {0};
static semver_t semver = {0};
static bool semver_initialized = false;

// Windows-converted version of language_check_package_path
static bool language_check_package_path(char *package_path, const char *package_path_format, ...) {
  va_list args;
  va_start(args, package_path_format);

  if (!package_path || !package_path_format) {
    va_end(args);
    return false;
  }

  char symlink_path[MAX_PATH] = {0};
  if (!snprintf_safer_va((char *)symlink_path, sizeof(symlink_path), package_path_format, args)) {
    DD_LOG_WARNING("failed to format package path");
    va_end(args);
    return false;
  }

  if (GetFullPathNameA(symlink_path, MAX_PATH, package_path, NULL) == 0) {
    DD_LOG_WARNING("failed to get realpath for %s", symlink_path);
    va_end(args);
    return false;
  }

  if (_access(package_path, 0) != 0) {
    DD_LOG_WARNING("failed to access %s", package_path);
    va_end(args);
    return false;
  }

  va_end(args);
  return true;
}

// clang-format off
static const language_operations *languages[] = {
    &jvm_operations,
  &dotnet_operations, 
};
// clang-format on

static void detect_language() {
  for (size_t i = 0; i < ARRAY_LENGTH(languages); ++i) {
    if (languages[i]->is_match()) {
      detected_language = languages[i];
      detected_language->get_version_string(lang_version, sizeof(lang_version));
      return;
    }
  }

  return;
}

void language_init() {
  detect_language();
  if (detected_language == NULL) {
    DD_LOG_WARNING("no language detected");
    return;
  }

  DD_LOG_DEBUG("detected language: '%s'", language_name());
  DD_LOG_DEBUG("detected language version: '%s'", language_version());
  return;
}

const language_operations *language_detected() {
  return detected_language;
}

const char *language_name() {
  if (detected_language == NULL) {
    return "";
  }

  return detected_language->codename;
}

const char *language_version() {
  if (detected_language == NULL || lang_version[0] == '\0') {
    return "";
  }

  return lang_version;
}

semver_t *language_version_semver() {
  if (semver_initialized) {
    return &semver;
  }
  semver_initialized = true;

  if (!semver_from_string(language_version(), &semver)) {
    semver = (semver_t){0};
    return NULL;
  }

  return &semver;
}

const char *language_sdk_version() {
  return sdk_version;
}

char *language_package_path(
    char *package_path,
    const char *package_name,
    const char *package_canary_file,
    const char *deb_pkg_dirs[]
) {
  (void)deb_pkg_dirs;
  if (!package_path || !package_name || !package_canary_file) {
    return NULL;
  }

  // First try the OCI packages path
  const char *subdir[] = {
      "experiment",
      "stable",
  };

  for (size_t ix = 0; ix < ARRAY_LENGTH(subdir); ix++) {
    if (language_check_package_path(
            package_path, DATADOG_OCI_PACKAGES_PATH "\\datadog-apm-library-%s\\%s\\%s",
            package_name, subdir[ix], package_canary_file
        )) {
      // we must return the path without the canary file
      size_t path_len = strlen(package_path);
      size_t canary_len = strlen(package_canary_file);
      package_path[path_len - canary_len - 1] = '\0';
      return package_path;
    }
  }

  return NULL;
}

void set_language(const language_operations *op, const char *version) {
  detected_language = op;
  strncpy_safer(lang_version, version, sizeof(lang_version) - 1);
}

void set_sdk_version(char *raw_version) {
  strncpy_safer(sdk_version, raw_version, sizeof(sdk_version) - 1);
}
