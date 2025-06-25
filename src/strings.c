#define _GNU_SOURCE
#include <stdarg.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>

#include <dd/strings.h>

__attribute__((format(printf, 3, 4))) bool
snprintf_safer(char *buf, size_t buf_size, const char *format, ...) {
  va_list args;
  va_start(args, format);
  int written = vsnprintf(buf, buf_size, format, args);
  va_end(args);

  return (written >= 0 && (size_t)written < buf_size) ? true : false;
}

size_t strncpy_safer(char *dest, const char *src, size_t dest_size) {
  if (!dest || !src) {
    return false;
  }

  size_t src_len = strnlen(src, dest_size);
  if (src_len + 1 > dest_size) {
    return 0;
  }
  strncpy(dest, src, dest_size);
  dest[dest_size - 1] = '\0';

  return src_len;
}
