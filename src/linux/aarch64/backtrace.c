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

// Returns the number of frames stored in buffer (including PC and LR).
// The order is [PC, LR?, caller1, caller2, ...].
int backtrace_from_ucontext(void **buffer, size_t size, const ucontext_t *uc) {
  if (!buffer || size == 0 || !uc)
    return 0;

  size_t n = 0;

  const struct sigcontext *sc = &uc->uc_mcontext;

  // PC holds the address of the next instruction to be executed.
  uintptr_t pc = sc->pc;

  // FP points to the base of the current stack frame.
  // Each frame stores the previous fp and the saved lr, forming a linked list of frames.
  uintptr_t fp = sc->regs[29];

  // LR holds the address to return to when the current function finishes.
  uintptr_t lr = sc->regs[30];

  // Add the PC address at the time of the signal
  if (pc) {
    buffer[n++] = (void *)pc;
  }

  // The current LR usually points to the caller and is often useful as the 2nd frame, though not
  // guaranteed (e.g. leaf functions or signal frames may differ)
  if (lr && n < size) {
    buffer[n++] = (void *)lr;
  }

  // Walk the frame pointer chain ([fp] prev_fp ; [fp+1] saved LR)
  while (n < size && fp) {
    // Check that the frame pointer is aligned
    if (!ALIGNED_8BYTES(fp)) {
      break;
    }

    // [fp] = previous frame pointer (x29),
    // [fp+1] = saved link register (x30, return address)
    // Each function call saves x29/x30 on the stack, forming a linked list of frames.
    uintptr_t prev_fp = ((uintptr_t *)fp)[0];
    uintptr_t ret = ((uintptr_t *)fp)[1];  // saved LR

    // Check that the return address is valid: not null or low address (invalid code region)
    if (ret <= MMAP_MIN_ADDR) {
      break;
    }
    buffer[n++] = (void *)ret;

    // Check that the previous frame pointer makes sense (monotonic and within a reasonable range)
    if (prev_fp <= fp || prev_fp - fp > MAX_FRAME_SIZE) {
      break;
    }

    fp = prev_fp;
  }

  return (int)n;
}
