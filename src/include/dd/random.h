#pragma once

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

/**
 * @brief Fills a buffer with random bytes.
 *
 * This function writes exactly `len` bytes of random data into the
 * memory region pointed to by `buffer`.
 *
 * @param[out] buffer Pointer to a memory buffer that will received the random bytes.
 *                    The buffer must be allocated by the caller.
 *
 * @param[in] len Number of random bytes to generate and write into @p buffer.
 *
 * @return `true` if the operation is successfull, `false` otherwise.
 */
bool dd_random_bytes(uint8_t *buffer, size_t len);
