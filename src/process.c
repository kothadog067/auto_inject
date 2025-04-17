#include "process.h"

void read_args(ctx_t *ctx, args_t *args, void **end_of_argv, int argc_max) {
  int argv_count = 0;
  void **search_ptr = end_of_argv;

  /**
   * The layout of argc,argv looks like this (high to low) (3-argument example):
   *
   * [end_of_argv     ] 0xffffaaaabbbbcccc (argv[2])
   * [end_of_argv - 16] 0xeeeeffffaaaabbbb (argv[1])
   * [end_of_argv - 32] 0xddddeeeeffffaaaa (argv[0])
   * [end_of_argv - 48] 0x00000000 (padding)
   * [end_of_argv - 56] 0x30000000 ((int)3 argc
   *
   *
   * We are tracing back `argv` (an array of `char*`) all the way back to `argc`.
   * To ensure we don't accidentally trace too far, we limit it to known values:
   * `search_ptr` should eventually point to `argc`, so we check if at any given point,
   * the value we get after dereferencing the pointer is below the maximum argument count
   * the system supports (`_SC_ARG_MAX`). No valid pointer should have a value that low, so
   * this indicates that we have found argc. We also ensure that the number of pointers we
   * iterated over in the array is less than the maximum supported argument count, and that
   * the argc we find matches the number of argv pointers we've found.
   *
   * While looping, we cast search_ptr to (size_t *) before dereferencing it, relying on the
   * zero padding that is present on the stack to make a valid 64-bit integer out of the 32-bit
   * int. This allows us to treat each pointer element as an integer, where all pointers will
   * be large and the argc we are searching for will be small.
   */
  while (*((size_t *)search_ptr) > (size_t)argc_max && argv_count < argc_max) {
    search_ptr--;
    argv_count++;
  }
  args->argc = *((int *)search_ptr);
  if (argv_count != args->argc) {
    ctx_set_error(
        ctx,
        "Something bad happened while trying to parse argc & argv,\n \
            argc doesn't agree with the difference between **environ and **search_ptr"
    );
    return;
  }
  args->argv = ((char **)search_ptr + 1);
}
