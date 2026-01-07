#pragma once

#include <stddef.h>
#include <ucontext.h>

/**
 * @brief Fills `buffer` with return addresses taken from the stack of the faulting thread, starting
 * from the registers stored in `uc`.
 *
 * @param buffer The buffer to fill with return addresses.
 * @param size The size of the buffer.
 * @param uc The ucontext_t of the faulting thread.
 * @return The number of return addresses filled into the buffer.
 */
int backtrace_from_ucontext(void **buffer, size_t size, const ucontext_t *uc);
