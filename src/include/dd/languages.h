#pragma once

#include <stddef.h>

#include <dd/attrs.h>
#include <dd/envs_injector.h>
#include <dd/version.h>

typedef struct language_operations {
  bool (*is_match)(void);
  const version_tuple_t *(*get_version)(void);
  void (*inject)(void);

  int (*update_workload_selection)(void);

  // Returns the path to requirements.bin for this language, or NULL if not found.
  const char *(*get_requirements_path)(void);

  const char *codename;  // Static string identifying the runtime: "jvm",
                         // "php", "nodejs", "dotnet", "python", "ruby", "nginx"
} language_operations;

void language_init(void);
const language_operations *language_detected(void);
const char *language_name(void);
const char *language_version(void);
const semver_t *language_version_semver(void);
const char *language_sdk_version(void);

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

/**
 * @brief Resolve the path to requirements.bin. If requirements.bin is not found in the package
 path, then fallback to install_path()/requirements/<fallback_lang>/requirements.bin.
 *
 * @param package_path   The package directory from language_package_path(), or NULL.
 * @param fallback_lang  Language name for the fallback path (e.g. "java", "python").
 * @return Path to requirements.bin in a static buffer, or NULL if not found.
 */
const char *language_resolve_requirements_path(const char *package_path, const char *fallback_lang);
