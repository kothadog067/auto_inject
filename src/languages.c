#define _GNU_SOURCE
#include <ctype.h>
#include <limits.h>
#include <stddef.h>
#include <stdlib.h>
#include <unistd.h>

#include <dd/arena.h>
#include <dd/arena_str.h>
#include <dd/crashtracker.h>
#include <dd/inject.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/strings.h>
#include <dd/version.h>
#include <dd/workload_selection.h>

#include "lang/dotnet/dotnet.h"
#include "lang/jvm/jvm.h"
#include "lang/nodejs/nodejs.h"
#include "lang/php/php.h"
#include "lang/python/python.h"
#include "lang/ruby/ruby.h"

#define VERSION_STRING_PATTERN "MMM.bbb.ppp"

#define DATADOG_OCI_PACKAGES_PATH "/opt/datadog-packages"
#define DATADOG_DEB_RPM_PACKAGES_PATH "/opt/datadog/apm/library"

#define SDK_VERSION_MAX_LEN 127

// clang-format off
const language_operations *languages[] = {
    &python_operations,
    &nodejs_operations,
    &jvm_operations,
    &php_operations,
    &ruby_operations,
    &dotnet_operations // as dotnet is the slowest, let's keep it last :)
};
// clang-format on

const language_operations *detected_language = NULL;
char version[sizeof(VERSION_STRING_PATTERN)] = {0};
char sdk_version[SDK_VERSION_MAX_LEN + 1] = {0};

static semver_t semver = {0};
static bool semver_initialized = false;

void set_language(const language_operations *language, const char *language_version) {
  detected_language = language;
  if (language_version) {
    strcpy(version, language_version);
    semver_initialized = false;
  }

  if (language) {
    wls_set_process_runtime(language->codename);
  }
  wls_set_process_runtime_version(language_version);
}

static void detect_language() {
  for (size_t ix = 0; ix < ARRAY_LENGTH(languages); ix++) {
    if (!languages[ix]->is_match()) {
      continue;
    }

    set_language(languages[ix], NULL);
    languages[ix]->get_version_string(version, sizeof(version));

    // Populate workload selection evaluators if the language supports it
    if (languages[ix]->update_workload_selection) {
      languages[ix]->update_workload_selection();
    }

    break;
  }
}

void language_init() {
  DD_STAGE(LANGUAGE_INIT);

  detect_language();
}

const language_operations *language_detected() {
  return detected_language;
}

const char *language_name() {
  if (!detected_language) {
    return "";
  }

  return detected_language->codename;
}

const char *language_version() {
  if (!detected_language || version[0] == '\0') {
    return "";
  }

  return version;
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

static int is_safe_version_char(char c) {
  return isalnum((unsigned char)c) || c == '.' || c == '+' || c == '-' || c == '_' || c == '/' ||
         c == '~';
}

void sanitize_sdk_version(char *raw_version, size_t max_len) {
  size_t i, j = 0;
  for (i = 0; raw_version[i] != '\0' && j < max_len; i++) {
    raw_version[i] = is_safe_version_char(raw_version[i]) ? raw_version[i] : ' ';
  }
}

void set_sdk_version(char *raw_version) {
  strncpy_safer(sdk_version, raw_version, sizeof(sdk_version) - 1);
  sanitize_sdk_version(sdk_version, sizeof(sdk_version) - 1);
  sdk_version[sizeof(sdk_version) - 1] = '\0';
}

static void read_sdk_version(const char *package_path) {
  char sdk_version_path[PATH_MAX] = {0};
  if (!snprintf_safer(sdk_version_path, sizeof(sdk_version_path), "%s/version", package_path)) {
    DD_LOG_WARNING("failed to format sdk version path");
    return;
  }

  FILE *file = fopen(sdk_version_path, "r");
  if (!file) {
    DD_LOG_WARNING("failed to open sdk version file");
    return;
  }

  char raw_version[SDK_VERSION_MAX_LEN + 1] = {0};
  if (!fgets(raw_version, sizeof(raw_version), file)) {
    fclose(file);
    DD_LOG_WARNING("failed to read sdk version file");
    return;
  }
  fclose(file);

  set_sdk_version(raw_version);
}

__attribute__((format(printf, 2, 3))) static bool
language_check_package_path(char *package_path, const char *package_path_format, ...) {
  va_list args;
  va_start(args, package_path_format);

  if (!package_path || !package_path_format) {
    return false;
  }

  char symlink_path[PATH_MAX] = {0};
  if (!snprintf_safer_va((char *)symlink_path, sizeof(symlink_path), package_path_format, args)) {
    DD_LOG_WARNING("failed to format package path");
    return false;
  }

  if (realpath(symlink_path, package_path) == NULL) {
    DD_LOG_WARNING("failed to get realpath for %s", symlink_path);
    return false;
  }

  if (access(package_path, F_OK) != 0) {
    DD_LOG_WARNING("failed to access %s", package_path);
    return false;
  }

  return true;
}

char *language_package_path(
    char *package_path,
    const char *package_name,
    const char *package_canary_file,
    const char *deb_pkg_dirs[]
) {
  if (!package_path || !package_name || !package_canary_file || !deb_pkg_dirs) {
    return NULL;
  }

  // First try the OCI packages path
  const char *subdir[] = {
      "experiment",
      "stable",
  };
  for (size_t ix = 0; ix < ARRAY_LENGTH(subdir); ix++) {
    if (language_check_package_path(
            package_path, DATADOG_OCI_PACKAGES_PATH "/%s/%s/%s", package_name, subdir[ix],
            package_canary_file
        )) {
      // we must return the path without the canary file
      package_path[strlen(package_path) - strlen(package_canary_file) - 1] = '\0';

      goto found;
    }
  }

  // Fallback to legacy deb/rpm package path
  for (size_t i = 0; deb_pkg_dirs[i] != NULL; ++i) {
    if (language_check_package_path(
            package_path, DATADOG_DEB_RPM_PACKAGES_PATH "/%s", deb_pkg_dirs[i]
        )) {
      goto found;
    }
  }

  return NULL;

found:
  read_sdk_version(package_path);
  return package_path;
}
