#define _GNU_SOURCE
#include <limits.h>

#include <dd/log.h>
#include <dd/proc_pid_maps.h>
#include <dd/process.h>
#include <dd/workload_selection.h>
#include "process.h"

#define PROC_FS_EXE "/proc/self/exe"

char main_exec_path[PATH_MAX];

#include <dd/policies/evaluator_default.h>

#include <libgen.h>
#include <linux/limits.h>

#define PROC_FS_EXE "/proc/self/exe"

// environ is a pointer to the process's environment.
extern char **environ;
// environ_bkp is a copy of the process's original environment.
// Changes to the process environment using e.g. setenv can result_t in
// a new environ pointer, meaning we can no longer use it to find argv.
// We backup the original environment pointer early in the init procedure
// in order to ensure we can find argv when we need to.
static char **environ_bkp;

static result_t process_populate_main_exec_path() {
  // Read the executable path
  ssize_t len = readlink(PROC_FS_EXE, main_exec_path, sizeof(main_exec_path) - 1);
  if (len == -1) {
    result_t err = error_from_errno();
    // TODO: implement a solution that does not rely solely on procfs (as it might be
    // inaccessible/absent)
    DD_LOG_ERROR("could not read " PROC_FS_EXE);
    return err;
  } else if (len == 0) {
    return error_msg("the path of the current executable is of length zero");
  }
  main_exec_path[len] = '\0';
  return result_ok;
}
args_t process_args = {.init = false};
char main_exec_path[PATH_MAX] = {0};  // main executable path, e.g. "/usr/bin/myapp"
char main_exec[PATH_MAX] = {0};       // main executable name, e.g. "myapp"

result_t populate_main_exec_path() {
  // Read the executable path
  ssize_t len = readlink(PROC_FS_EXE, main_exec_path, sizeof(main_exec_path) - 1);
  if (len == -1) {
    result_t err = error_from_errno();
    // TODO: implement a solution that does not rely solely on procfs (as it might be
    // inaccessible/absent)
    DD_LOG_ERROR("could not read " PROC_FS_EXE);
    return err;
  } else if (len == 0) {
    return error_msg("the path of the current executable is of length zero");
  }
  main_exec_path[len] = '\0';

  char *base = basename(main_exec_path);
  if (!base) {
    return error_msg("failed to get basename");
  }
  strncpy(main_exec, base, sizeof(main_exec) - 1);
  main_exec[sizeof(main_exec) - 1] = '\0';
  return result_ok;
}

const char *process_exe_path() {
  if (main_exec_path[0] == '\0') {
    result_t res = populate_main_exec_path();
    if (is_error(res)) {
      DD_LOG_ERROR(
          "error while populating main executable path: %s", res.msg ? res.msg : "error is missing"
      );
      return NULL;
    }
  }
  return main_exec_path;
}

const char *process_exe() {
  if (main_exec_path[0] == '\0') {
    result_t res = populate_main_exec_path();
    if (is_error(res)) {
      DD_LOG_ERROR(
          "error while populating main executable path: %s", res.msg ? res.msg : "error is missing"
      );
      return NULL;
    }
  }
  return main_exec;
}

static void update_policies() {
  wls_set_process_exe(process_exe());
  wls_set_process_exe_full_path(process_exe_path());
  wls_set_process_argv(
      ""
  );  // the value is ignored, but we need to set it to ensure the evaluator is registered
}

result_t process_init() {
  environ_bkp = environ;
  process_populate_main_exec_path();
  update_policies();
  return result_ok;
}

char *process_main_exec_path() {
  return main_exec_path;
}

bool extract_argv_argc(args_t *args) {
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

  ssize_t argc_max_res = sysconf(_SC_ARG_MAX);
  // According to https://man7.org/linux/man-pages/man3/sysconf.3.html#RETURN_VALUE this happens in
  // two cases Either there is an error, in which case ERRNO is non zero Or if the limit is
  // indererminate, in which case ERRNO is unchanged In practice the second case shoulnd't happen
  // because the specs requires that ARG_MAX is smaller than 1/4 of the stack size
  if (argc_max_res == -1) {
    return false;
  }
  return is_ok(read_args(args, search_ptr, (int)argc_max_res));
}

args_t *process_get_args() {
  if (!process_args.init) {
    extract_argv_argc(&process_args);
  }

  return &process_args;
}

result_t read_args(args_t *args, void **end_of_argv, int argc_max) {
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
    return error_msg(
        "Something bad happened while trying to parse argc & argv,\n \
            argc doesn't agree with the difference between **environ and **search_ptr"
    );
  }
  args->argv = ((char **)search_ptr + 1);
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

plcs_evaluation_result process_argv_evaluator(
    const char *policy,
    const plcs_string_comparator cmp,
    const char *ctx __attribute__((unused)),
    const char *description __attribute__((unused)),
    plcs_string_evaluators eval_id __attribute__((unused))
) {
  for (size_t i = 0; i < (size_t)process_args.argc; i++) {
    plcs_evaluation_result res =
        plcs_default_string_evaluator(policy, cmp, process_args.argv[i], description, eval_id);
    if (res == EVAL_RESULT_TRUE) {
      return res;
    }
  }

  return EVAL_RESULT_FALSE;  // if we reach here, no match was found
}
