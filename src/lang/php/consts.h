#pragma once

#include <dd/platform.h>

#define PHP_STABLE_DIR                                                                             \
  "datadog-apm-library-php/"                                                                       \
  "stable/"
#define PHP_LOADER_DIR_GNU PHP_STABLE_DIR "/linux-gnu/loader"
#define PHP_LOADER_DIR_MUSL PHP_STABLE_DIR "/linux-musl/loader"

const char *php_entry_point_old_path_musl = PREFIX_OLD_PKG_PATH PHP_LOADER_DIR_MUSL;
const char *php_entry_point_old_path_gnu = PREFIX_OLD_PKG_PATH PHP_LOADER_DIR_GNU;
const char *php_entry_point_oci_path_musl = PREFIX_OCI_PKG_PATH PHP_LOADER_DIR_MUSL;
const char *php_entry_point_oci_path_gnu = PREFIX_OCI_PKG_PATH PHP_LOADER_DIR_GNU;
