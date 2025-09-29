#define _GNU_SOURCE
#include <stdarg.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>

#include <dd/strings.h>

__attribute__((format(gnu_printf, 3, 0))) bool
snprintf_safer_va(char *buf, size_t buf_size, const char *format, va_list args) {
  int written = vsnprintf(buf, buf_size, format, args);
  return (written >= 0 && (size_t)written < buf_size);
}

__attribute__((format(printf, 3, 4))) bool
snprintf_safer(char *buf, size_t buf_size, const char *format, ...) {
  va_list args;
  va_start(args, format);
  bool result = snprintf_safer_va(buf, buf_size, format, args);
  va_end(args);

  return result;
}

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

bool str_equal(const char *str1, const char *str2) {
  if (!str1 || !str2) {
    return false;
  }

  return strcmp(str1, str2) == 0;
}

void str_remove(char *str, const char *sub) {
  if (!str || !sub) {
    return;
  }

  size_t len_sub = strlen(sub);
  if (len_sub == 0) {
    return;
  }

  char *pos;
  while ((pos = strstr(str, sub)) != NULL) {
    memmove(pos, pos + len_sub, strlen(pos + len_sub) + 1);
  }
}
