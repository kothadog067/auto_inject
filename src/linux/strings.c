#define _GNU_SOURCE
#include "strings.h"
#include <dd/strings.h>
#include <stdarg.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>

bool strncpy_safer(char *dest, const char *src, size_t dest_size) {
  if (!dest || !src) {
    return false;
  }

  size_t src_len = strnlen(src, dest_size);
  if (src_len + 1 > dest_size) {
    return false;
  }
  strncpy(dest, src, dest_size);
  dest[dest_size - 1] = '\0';

  return true;
}
