#define _GNU_SOURCE
#include <stdarg.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>

#include <dd/strings.h>

#include "strings.h"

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

const char *path_basename(const char *path) {
  if (!path) {
    return NULL;
  }

  const char *basename = strrchr(path, '\\');
  if (!basename) {
    basename = strrchr(path, '/');
  }

  return basename ? basename + 1 : path;
}
