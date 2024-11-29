// need to add copyright header!
#define _GNU_SOURCE

#include <assert.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <dd/languages.h>

#include "php.h"

// Since at least PHP 4.0
EXTERN_WEAK int zend_startup_module(void *);

// Since PHP 7.0, still present in PHP 8.4
EXTERN_WEAK void *zend_get_call_trampoline_func(void *, void *, int);

// Since PHP 8.0, still present in PHP 8.4
EXTERN_WEAK void *zend_ce_stringable;

int php_match(void) { return zend_startup_module ? 1 : 0; }

int php_get_version_string(char *out, size_t out_max_len) {
  if (&zend_ce_stringable) {
    strncpy_s(out, "8", out_max_len);
  } else if (zend_get_call_trampoline_func) {
    strncpy_s(out, "7", out_max_len);
  } else {
    strncpy_s(out, "5", out_max_len);
  }

  return 1;
}

language_operations const php_operations = {.codename = "php",
                                            .get_version_string =
                                                php_get_version_string,
                                            .is_match = php_match};
