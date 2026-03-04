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
#include <dd/paths.h>
#include <dd/strings.h>
#include <dd/version.h>

#include "../languages.h"
#include "dotnet.h"
#include "install_paths.h"
#include "java.h"

const language_operations *languages[] = {
    &jvm_operations,
    &dotnet_operations,
};

size_t languages_count = ARRAY_LENGTH(languages);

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

  const char *datadog_path = get_datadog_path();
  if (!datadog_path) {
    DD_LOG_ERROR("failed to get Datadog base path");
    return NULL;
  }

  const char *subdir[] = {
      "experiment",
      "stable",
  };

  for (size_t ix = 0; ix < ARRAY_LENGTH(subdir); ix++) {
    if (language_check_package_path(
            package_path, "%s\\Installer\\packages\\datadog-apm-library-%s\\%s\\%s", datadog_path,
            package_name, subdir[ix], package_canary_file
        )) {
      // we must return the path without the canary file
      size_t path_len = strlen(package_path);
      size_t canary_len = strlen(package_canary_file);
      package_path[path_len - canary_len - 1] = '\0';
      DD_LOG_DEBUG("Package path found: %s", package_path);
      return package_path;
    }
  }

  return NULL;
}

const char *
language_resolve_requirements_path(const char *package_path, const char *fallback_lang) {
  static char path_buf[MAX_PATH] = {0};

  if (!fallback_lang) {
    return NULL;
  }

  if (package_path &&
      snprintf_safer(path_buf, sizeof(path_buf), "%s\\requirements.bin", package_path) &&
      _access(path_buf, 0) == 0) {
    return path_buf;
  }

  const char *base = install_path();
  if (base &&
      snprintf_safer(
          path_buf, sizeof(path_buf), "%s\\requirements\\%s\\requirements.bin", base, fallback_lang
      ) &&
      _access(path_buf, 0) == 0) {
    return path_buf;
  }

  DD_LOG_DEBUG("could not find requirements.bin for %s", fallback_lang);
  return NULL;
}
