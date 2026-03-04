#define _GNU_SOURCE

#include <limits.h>
#include <unistd.h>

#include <dd/inject.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/paths.h>
#include <dd/strings.h>
#include <dd/version.h>

#include "../languages.h"

#include "../lang/dotnet/dotnet.h"
#include "../lang/golang/golang.h"
#include "../lang/jvm/jvm.h"
#include "../lang/nodejs/nodejs.h"
#include "../lang/php/php.h"
#include "../lang/python/python.h"
#include "../lang/ruby/ruby.h"
#include "apps/nginx/nginx.h"

#define DATADOG_OCI_PACKAGES_PATH "/opt/datadog-packages"
#define DATADOG_DEB_RPM_PACKAGES_PATH "/opt/datadog/apm/library"

// clang-format off
const language_operations *languages[] = {
    &python_operations,
    &nodejs_operations,
    &php_operations,
    &ruby_operations,
    &jvm_operations,   // version extraction might slow things down
    &nginx_operations,
    &dotnet_operations,
    &golang_operations, // detection-only: telemetry, no injection
};
// clang-format on

size_t languages_count = ARRAY_LENGTH(languages);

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

const char *
language_resolve_requirements_path(const char *package_path, const char *fallback_lang) {
  static char path_buf[PATH_MAX];

  if (!fallback_lang) {
    return NULL;
  }

  if (package_path &&
      snprintf_safer(path_buf, sizeof(path_buf), "%s/requirements.bin", package_path) &&
      access(path_buf, F_OK) == 0) {
    return path_buf;
  }

  if (snprintf_safer(
          path_buf, sizeof(path_buf), "%s/requirements/%s/requirements.bin", install_path(),
          fallback_lang
      ) &&
      access(path_buf, F_OK) == 0) {
    return path_buf;
  }

  DD_LOG_DEBUG("could not find requirements.bin for %s", fallback_lang);
  return NULL;
}
