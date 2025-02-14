#pragma once

#include <dd/platform.h>

#define PHP_STABLE_DIR                                                                             \
  "datadog-apm-library-php/"                                                                       \
  "stable/"
#define PHP_LOADER_DIR_GNU PHP_STABLE_DIR "/linux-gnu/loader"
#define PHP_LOADER_DIR_MUSL PHP_STABLE_DIR "/linux-musl/loader"

const char *php_entry_point_k8s_musl = PREFIX_K8S PHP_LOADER_DIR_MUSL;
const char *php_entry_point_k8s_gnu = PREFIX_K8S PHP_LOADER_DIR_GNU;
const char *php_entry_point_other_musl = PREFIX_OTHER PHP_LOADER_DIR_MUSL;
const char *php_entry_point_other_gnu = PREFIX_OTHER PHP_LOADER_DIR_GNU;
