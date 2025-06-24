#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>

#include "dd/arena.h"

arena_t arena_new(void *buffer, size_t size) {
  arena_t arena;
  arena.buffer = (uint8_t *)buffer;
  arena.size = size;
  arena.offset = 0;

  memset(arena.buffer, 0, size);

  return arena;
}

void *arena_alloc_aligned(arena_t *arena, size_t size, size_t alignment) {
  uintptr_t current = (uintptr_t)(arena->buffer + arena->offset);
  uintptr_t aligned = (current + (alignment - 1)) & ~(uintptr_t)(alignment - 1);
  size_t new_offset = aligned - (uintptr_t)arena->buffer + size;

  if (new_offset > arena->size) {
    return NULL;
  }

  // Reconstruct the aligned pointer relative to arena->buffer.
  // Although we could return (void *)aligned directly, rebuilding it this way
  // ensures the returned pointer is explicitly derived from the original buffer.
  // This helps memory analysis tools (like Valgrind or AddressSanitizer)
  // understand that the pointer belongs to the allocated region.
  void *ptr = (void *)(arena->buffer + aligned - (uintptr_t)arena->buffer);

  arena->offset = new_offset;
  return ptr;
}
