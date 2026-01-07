#define _GNU_SOURCE
#include <signal.h>
#include <stddef.h>
#include <stdint.h>
#include <ucontext.h>

#define ALIGNED_8BYTES(p) ((p & 0b111) == 0)

// The minimum address of the mmap region.
// See: https://elixir.bootlin.com/linux/v6.17.4/source/mm/Kconfig#L753
const uintptr_t MMAP_MIN_ADDR = 0x10000UL;

// Arbitrary maximum frame size to help detect invalid frame pointers.
// If the frame pointer is too large, it is likely invalid.
const uintptr_t MAX_FRAME_SIZE = 0x100000;  // 1MiB

// Returns the number of frames stored in buffer (including the RIP).
// The order is [RIP, caller1, caller2, ...].
// Walks the frame pointer chain (RBP) to collect return addresses.
int backtrace_from_ucontext(void **buffer, size_t size, const ucontext_t *uc) {
  if (!buffer || size == 0 || !uc) {
    return 0;
  }

  size_t n = 0;

  uintptr_t rip = 0, rbp = 0;

  // RIP Holds the address of the next instruction to be executed.
  rip = (uintptr_t)uc->uc_mcontext.gregs[REG_RIP];

  // RBP points to the base of the current stack frame.
  // The previous frame pointer and return address are stored on the stack at this address.
  rbp = (uintptr_t)uc->uc_mcontext.gregs[REG_RBP];

  // Add the RIP address at the time of the signal
  if (rip) {
    buffer[n++] = (void *)rip;
  }

  // Walk the frame pointer chain
  while (n < size && rbp) {
    // Check that the frame pointer is aligned and not too low (invalid code region)
    if (!ALIGNED_8BYTES(rbp) || rbp < MMAP_MIN_ADDR) {
      break;
    }

    // [rbp] = prev_fp
    // [rbp+1] = return address
    uintptr_t prev_rbp = ((uintptr_t *)rbp)[0];
    uintptr_t ret = ((uintptr_t *)rbp)[1];

    // Check that the return address is valid: not null or low address (invalid code region)
    if (ret <= MMAP_MIN_ADDR) {
      break;
    }

    buffer[n++] = (void *)ret;

    // Check that the previous frame pointer makes sense (monotonic and within a reasonable range)
    if (prev_rbp <= rbp || prev_rbp - rbp > MAX_FRAME_SIZE) {
      break;
    }
    rbp = prev_rbp;
  }

  return (int)n;
}
