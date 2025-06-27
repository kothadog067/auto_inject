#define _GNU_SOURCE
#include "process.h"
#include <dd/log.h>
#include <dd/proc_pid_maps.h>
#include <dd/process.h>
#include <dd/strings.h>
#include <dd/telemetry.h>
#include <fcntl.h>
#include <time.h>

// environ is a pointer to the process's environment.
extern char **environ;
// environ_bkp is a copy of the process's original environment.
// Changes to the process environment using e.g. setenv can result in
// a new environ pointer, meaning we can no longer use it to find argv.
// We backup the original environment pointer early in the init procedure
// in order to ensure we can find argv when we need to.
static char **environ_bkp;

// static storage for values exposed through module functions.
static args_t proc_args = {0};
static char *command_line = NULL;
static int64_t create_time_millis = 0;

result init_process() {
  environ_bkp = environ;

  // learn the maximum possible size of our args
  ssize_t sargs_max_size = sysconf(_SC_ARG_MAX);
  // According to https://man7.org/linux/man-pages/man3/sysconf.3.html#RETURN_VALUE this happens in
  // two cases Either there is an error, in which case ERRNO is non zero Or if the limit is
  // indererminate, in which case ERRNO is unchanged In practice the second case shoulnd't happen
  // because the specs requires that ARG_MAX is smaller than 1/4 of the stack size
  if (sargs_max_size == -1) {
    return error_msg("Cannot init process module: failed to get max possible argument size.");
  }
  size_t args_max_size = (size_t)sargs_max_size;

  if (!process_get_args(&proc_args, args_max_size)) {
    TELEMETRY_INCR("inject.error", "reason:failed_to_find_argv");
    return error_msg("failed to identify process args");
  }

  return set_process_command_line(&proc_args, args_max_size);
}

const args_t *process_args() {
  return &proc_args;
}

bool process_get_args(args_t *args, size_t args_max_size) {
  /**
   * According to the
   *  - kernel source (https://elixir.bootlin.com/linux/v5.19.17/source/fs/binfmt_elf.c#L325)
   *  - musl (https://elixir.bootlin.com/musl/v1.2.5/source/src/env/__libc_start_main.c#L75)
   *  - glibc (https://elixir.bootlin.com/glibc/glibc-2.40.9000/source/sysdeps/x86_64/start.S#L46)
   *
   * argc, argv, and envp have the following layout:
   *
   *  ??                ????
   *  sp                argc   // a small number (under ARG_MAX)
   *  sp + 1            argv
   *  sp + 1 + argc     NULL (0)
   *  sp + 1 + argc + 1 envp
   *
   * We have a pointer to envp (extern char** envp) so all we're left to do is trace back:
   *
   */

  // we want search_ptr to point to the latest char* in argv, it is guarenteed to have at least one
  // ptr in argv to represent the executed file.
  void **search_ptr = (void **)environ_bkp - 2;
  return is_ok(read_args(args, search_ptr, (int)args_max_size));
}

result read_args(args_t *args, void **end_of_argv, int argc_max) {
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
  int *argcp = (int *)&args->argc;
  *argcp = *((int *)search_ptr);
  if (argv_count != args->argc) {
    return error_msg(
        "Something bad happened while trying to parse argc & argv,\n \
            argc doesn't agree with the difference between **environ and **search_ptr"
    );
  }
  const char ***argvp = (const char ***)&args->argv;
  *argvp = ((const char **)search_ptr + 1);
  return result_ok;
}

// Checks that original envrion pointer points to the original envp array.
//
// This arrays is at the base of the stack, so we compare the current frame pointer with the value
// of environ. If environ is at a higher adress than the frame pointer, within 8Mib (the default
// stack size) we consider that it is very likely the original one.
//
// In practice, if the env variables are changed, a new env char is allocated, and the heap is
// placed at a lower adress than the stacks.
bool is_environ_original_envp(void) {
  memory_region_t stack = {.low = 0, .high = 0, .name = "[stack]"};

  // get stack memory region from /proc/self/maps
  // check if environ is in that area (=original environ)
  // or if it's outisde (=environ was modified and reallocated on the heap)
  if (populate_regions_from_self_maps(&stack)) {
    return (uintptr_t)environ_bkp >= stack.low && (uintptr_t)environ_bkp <= stack.high;
  }
  return false;
}

const char *process_command_line() {
  return command_line;
}

result set_process_command_line(args_t *args, size_t args_max_size) {
  // We allocate this and never free. That is ok.
  // We would prefer to allocate this statically, but we cannot
  // know args_max_size at compile time.
  command_line = calloc(args_max_size, 1);
  size_t copied = 0;
  for (const char *const *arg = args->argv; *arg != NULL; arg++) {
    // add a space between args
    if (arg != args->argv) {
      if (copied >= args_max_size - 1)
        goto error_oom;
      command_line[copied++] = ' ';
    }
    // copy the arg safely, or bail.
    size_t len = strncpy_safer(command_line + copied, (const char *)*arg, args_max_size - copied);
    if (!len)
      goto error_oom;
    copied += len;
  }
  return result_ok;

error_oom:
  // error_oom means we had more args than space to copy them to.
  // This should never happen, since arg size should be strictly < args_max_size,
  // but we will cover this case anyway.
  free(command_line);
  command_line = NULL;
  return error_msg("found more args that args_max_size.");
}

// Returns the boot time of the program in milliseconds since the epoch
int64_t boottime_ms() {
  struct timespec since_boot_tp;
  if (clock_gettime(CLOCK_BOOTTIME, &since_boot_tp) == -1) {
    return -1;
  }

  struct timespec current_tp;
  if (clock_gettime(CLOCK_REALTIME, &current_tp) == -1) {
    return -1;
  }

  int64_t current_ms = (int64_t)((current_tp.tv_sec * 1000) + (current_tp.tv_nsec / 1000000));
  int64_t since_boot_ms =
      (int64_t)((since_boot_tp.tv_sec * 1000) + (since_boot_tp.tv_nsec / 1000000));
  int64_t boottime_ms = current_ms - since_boot_ms;
  return boottime_ms;
}
// Returns a conversion of "ticks" to milliseconds.
int64_t ticks_to_ms(int64_t ticks) {
  int64_t ticks_per_sec = (int64_t)sysconf(_SC_CLK_TCK);
  if (ticks_per_sec == -1) {
    return -1;
  }
  return (ticks * 1000) / ticks_per_sec;
}

/**
 * @brief parse_starttime parses a proc_pid_stat(5) file, returning the starttime (22) field.
 * @param f should be a file opened for read to the start of the proc_pid_stat(5) file.
 * @return start time of the process in terms of "ticks" since boot
 */
int64_t parse_starttime(FILE *f) {
  int lastpos = 0;
  int n = 0;
  // Find last instance of ')' to know where process name ends.
  // FILE objects are buffered so this isn't as slow as it might seem.
  for (int c = fgetc(f); c != EOF; c = fgetc(f)) {
    if (c == ')') {
      lastpos = n;
    }
    n++;
  }

  // skip the ')' and the ' ' after the comm field.
  lastpos += 2;
  int ok = fseek(f, lastpos, SEEK_SET);
  if (ok != 0) {
    return -1;
  }

  long long unsigned int starttime;
  // Now we may begin parsing the regular fields, beginning at field 3
  // (See: https://www.man7.org/linux/man-pages/man5/proc_pid_stat.5.html)
  fscanf(
      f,
      "%*c %*d %*d %*d %*d %*d %*u %*u %*u %*u %*u %*u %*u"  // fields 3-15
      "%*d %*d %*d %*d %*d %*d %llu",                        // fields 16-22
      &starttime
  );

  return (int64_t)starttime;
}

int64_t process_create_time_millis() {
  return create_time_millis;
}

result set_process_create_time_millis() {
  FILE *f = fopen("/proc/self/stat", "r");
  if (f == NULL) {
    return error_from_errno();
  }

  int64_t ticks = parse_starttime(f);
  if (ticks == -1) {
    fclose(f);
    return error_msg("failed to parse starttime from /proc/self/stat");
  }
  fclose(f);

  int64_t proc_start = ticks_to_ms(ticks);
  if (proc_start == -1) {
    return error_msg("failed to calculate milliseconds per tick");
  }
  int64_t boot = boottime_ms();
  if (boot == -1) {
    return error_msg("failed to calculate system boot time");
  }
  create_time_millis = boot + proc_start;
  return result_ok;
}
