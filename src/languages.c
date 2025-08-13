#define _GNU_SOURCE
#include <limits.h>
#include <stddef.h>
#include <stdlib.h>
#include <unistd.h>

#include <dd/arena.h>
#include <dd/arena_str.h>
#include <dd/inject.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/strings.h>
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

static void set_language_detected() {
  for (size_t ix = 0; ix < ARRAY_LENGTH(languages); ix++) {
    if (!languages[ix]->is_match()) {
      continue;
    }

    detected_language = languages[ix];
    detected_language->get_version_string(version, sizeof(version));

    // update evaluation context (policies)
    wls_set_process_runtime(detected_language->codename);
    wls_set_process_runtime_version(version);
    break;
  }
}

void language_init() {
  set_language_detected();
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

      return package_path;
    }
  }

  // Fallback to legacy deb/rpm package path
  for (size_t i = 0; deb_pkg_dirs[i] != NULL; ++i) {
    if (language_check_package_path(
            package_path, DATADOG_DEB_RPM_PACKAGES_PATH "/%s", deb_pkg_dirs[i]
        )) {
      return package_path;
    }
  }

  return NULL;
}
