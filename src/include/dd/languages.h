#pragma once

#include <stddef.h>

#include <dd/attrs.h>
#include <dd/envs_injector.h>
#include <dd/version.h>

typedef struct language_operations {
  int (*is_match)();
  int (*get_version_semver)(semver_t *);
  // get_version_string must copy the version string into the char* of size size_t
  int (*get_version_string)(char *out, size_t out_len);
  void (*inject)();

  int (*update_workload_selection)();

  const char *codename;  // Static string containing the language name: "jvm",
                         // "php", "nodejs", "dotnet", "python"
} language_operations;

void language_init();
const language_operations *language_detected();
const char *language_name();
const char *language_version();
semver_t *language_version_semver();
const char *language_sdk_version();

/**
 * @brief Get the path to the package for the detected language
 *
 * @param package_path The buffer to store the package path. Must be at least PATH_MAX bytes long.
 * @param package_name The name of the OCI package
 * @param package_canary_file The name of the canary file, used to check if the package is
 * installed.
 * @param deb_pkg_dirs The list of deb/rpm package directories to search for the package. Must be
 * NULL terminated.
 *
 * @return The path to the package, or NULL if the package is not found.
 */
char *language_package_path(
    char *package_path,
    const char *package_name,
    const char *package_canary_file,
    const char *deb_pkg_dirs[]
);
