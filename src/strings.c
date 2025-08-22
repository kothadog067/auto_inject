#define _GNU_SOURCE
#include <stdarg.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#ifndef _WIN32
#include <strings.h>
#endif
#include <dd/strings.h>

#ifdef _WIN32
#define FORMAT_STRING_ATTRIBUTE(STRING_INDEX, FIRST_TO_CHECK)
#else
#define FORMAT_STRING_ATTRIBUTE(STRING_INDEX, FIRST_TO_CHECK)                                      \
  __attribute__((format(gnu_printf, STRING_INDEX, FIRST_TO_CHECK)))
#endif

FORMAT_STRING_ATTRIBUTE(3, 0)
bool snprintf_safer_va(char *buf, size_t buf_size, const char *format, va_list args) {
  int written = vsnprintf(buf, buf_size, format, args);
  return (written >= 0 && (size_t)written < buf_size);
}

FORMAT_STRING_ATTRIBUTE(3, 4)
bool snprintf_safer(char *buf, size_t buf_size, const char *format, ...) {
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
#ifdef _WIN32
#pragma warning(push)
#pragma warning(disable : 4996)
#endif
  strncpy(dest, src, dest_size);
#ifdef _WIN32
#pragma warning(pop)
#endif
  dest[dest_size - 1] = '\0';

  return true;
}

bool str_equal(const char *str1, const char *str2) {
  if (!str1 || !str2) {
    return false;
  }

  return strcmp(str1, str2) == 0;
}
