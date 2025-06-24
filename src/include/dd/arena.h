#pragma once

#include <stdalign.h>
#include <stddef.h>
#include <stdint.h>

typedef struct {
  uint8_t *buffer;
  size_t size;
  size_t offset;
} arena_t;

/**
 * @brief allocates a single object of the specified type from the arena.
 *
 * @param arena the arena to allocate from
 * @param Type the type to allocate
 * @return a pointer to the allocated object
 */
#define arena_alloc(arena, Type) ((Type *)arena_alloc_aligned((arena), sizeof(Type), alignof(Type)))

/**
 * @brief allocates and zero-initializes an array of objects from the arena.
 *
 * @param arena the arena to allocate from
 * @param Type the type of each element
 * @param N the number of elements to allocate
 * @return a pointer to the allocated and zero-initialized array
 */
#define arena_calloc(arena, Type, N)                                                               \
  ((Type *)arena_alloc_aligned((arena), sizeof(Type) * (N), alignof(Type)))

/**
 * @brief creates a new arena backed by a user-provided buffer.
 *
 * The arena will manage allocations from the given buffer. No dynamic memory is used.
 * The memory is zero-initialized.
 *
 * @param buffer the backing memory buffer
 * @param size the size of the buffer in bytes
 * @return an initialized arena_t
 */
arena_t arena_new(void *buffer, size_t size);

/**
 * @brief allocates a block of memory from the arena with proper alignment.
 *
 * @param arena the arena to allocate from
 * @param size the number of bytes to allocate
 * @param alignment the alignment requirement in bytes
 * @return a pointer to the allocated memory, or NULL if the allocation fails
 */
void *arena_alloc_aligned(arena_t *arena, size_t size, size_t alignment);
