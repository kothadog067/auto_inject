#define _GNU_SOURCE

#include "test.h"

#include <dd/arena_str.h>

UTEST(arena_str, concat) {
  uint8_t buffer[256] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  char *str = arena_str_concat(&arena, "hello", " my ", "", "friend", NULL);
  ASSERT_STREQ(str, "hello my friend");
}
