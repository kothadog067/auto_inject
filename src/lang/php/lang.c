// need to add copyright header!
#define _GNU_SOURCE

#include <assert.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <dd/languages.h>

#include "consts.h"
#include "php.h"

// Since at least PHP 4.0
EXTERN_WEAK int zend_startup_module(void *);

// Since PHP 7.0, still present in PHP 8.4
EXTERN_WEAK void *zend_get_call_trampoline_func(void *, void *, int);

// Since PHP 8.0, still present in PHP 8.4
EXTERN_WEAK void *zend_ce_stringable;

// Apache
EXTERN_WEAK const char *apr_version_string(void);

int php_match(void) {
  return (zend_startup_module || apr_version_string) ? 1 : 0;
}

int php_get_version_string(char *out, size_t out_max_len) {
  if (&zend_ce_stringable) {
    strncpy_s(out, "8", out_max_len);
  } else if (zend_get_call_trampoline_func) {
    strncpy_s(out, "7", out_max_len);
  } else if (zend_startup_module) {
    strncpy_s(out, "5", out_max_len);
  } else if (apr_version_string) {
    strncpy_s(out, "0", out_max_len);  // Potentially PHP (e.g. apache2)
  } else {
    return 0;
  }

  return 1;
}

int php_entry_point_path_exists(void) {
  if (is_k8s()) {
    return is_directory_exists(is_musl() ? php_entry_point_k8s_musl : php_entry_point_k8s_gnu);
  } else {
    return is_directory_exists(is_musl() ? php_entry_point_other_musl : php_entry_point_other_gnu);
  }
}

language_operations const php_operations = {
    .codename = "php",
    .entry_point_path_exists = php_entry_point_path_exists,
    .get_version_string = php_get_version_string,
    .is_match = php_match
};
