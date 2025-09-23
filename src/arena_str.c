#include <stdarg.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>

#include <dd/arena.h>

char *arena_str_concat_va(arena_t *arena, va_list args) {
  va_list args_copy;
  va_copy(args_copy, args);

  size_t total_len = 0;
  const char *value;

  while ((value = va_arg(args_copy, const char *)) != NULL) {
    total_len += strlen(value);
  }
  va_end(args_copy);

  char *str = arena_calloc(arena, char, total_len + 1);
  if (!str)
    return NULL;

  size_t offset = 0;
  while ((value = va_arg(args, const char *)) != NULL) {
    size_t len = strlen(value);
    memcpy(str + offset, value, len);
    offset += len;
  }

  str[offset] = '\0';
  return str;
}

char *arena_str_concat(arena_t *arena, ...) {
  va_list args;
  va_start(args, arena);

  char *result = arena_str_concat_va(arena, args);

  va_end(args);
  return result;
}

char *arena_str_dup(arena_t *arena, const char *str) {
  if (!str) {
    return NULL;
  }

  return arena_str_concat(arena, str, NULL);
}
