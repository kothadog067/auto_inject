#define _GNU_SOURCE

#include "test.h"

#include <dd/arena.h>

UTEST(arena, alloc) {
  uint8_t buffer[8] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  typedef struct {
    char data[7];
  } buf7;
  typedef struct {
    char data[1];
  } buf1;

  buf7 *ptr = arena_alloc(&arena, buf7);
  ASSERT_TRUE(ptr != NULL);

  buf1 *ptr2 = arena_alloc(&arena, buf1);
  ASSERT_TRUE(ptr2 != NULL);

  buf1 *ptr3 = arena_alloc(&arena, buf1);
  ASSERT_TRUE(ptr3 == NULL);
}

UTEST(arena, calloc) {
  uint8_t buffer[8] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  char *ptr = arena_calloc(&arena, char, 7);
  ASSERT_TRUE(ptr != NULL);

  char *ptr2 = arena_calloc(&arena, char, 1);
  ASSERT_TRUE(ptr2 != NULL);

  char *ptr3 = arena_calloc(&arena, char, 1);
  ASSERT_TRUE(ptr3 == NULL);
}
