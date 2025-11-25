#define _GNU_SOURCE
#include <elf.h>
#include <libgen.h>
#include <limits.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <sys/auxv.h>
#include <unistd.h>

#include <dd/crashtracker.h>
#include <dd/inject.h>
#include <dd/log.h>
#include <dd/proc_pid_maps.h>
#include <dd/process.h>
#include <dd/telemetry.h>
#include <dd/workload_selection.h>

#include "../process.h"

#define PROC_FS_EXE "/proc/self/exe"

// environ is a pointer to the process's environment.
extern char **environ;
// environ_bkp is a copy of the process's original environment.
// Changes to the process environment using e.g. setenv can result in
// a new environ pointer, meaning we can no longer use it to find argv.
// We backup the original environment pointer early in the init procedure
// in order to ensure we can find argv when we need to.
static char **environ_bkp;

static args_t process_args = {.argc = PROCESS_ARGS_UNINITIALIZED, .argv = NULL};

char main_exec_path[PATH_MAX];  // main executable path, e.g. "/usr/bin/myapp"
char *main_exec = NULL;         // main executable name, e.g. "myapp"

result read_args(args_t *args, int argc_max);

static bool populate_main_exec_path() {
  DD_STAGE(PROCESS_POPULATE_MAIN_EXEC_PATH);
  if (main_exec_path[0]) {
    return true;
  }

  // Read the executable path
  ssize_t len = readlink(PROC_FS_EXE, main_exec_path, sizeof(main_exec_path) - 1);
  if (len == -1) {
    // TODO: implement a solution that does not rely solely on procfs (as it might be
    // inaccessible/absent)
    DD_LOG_ERROR("could not read " PROC_FS_EXE);
    TELEMETRY_INCR("inject.anomaly", "reason:failed_to_read_proc_fs_exe");
    return false;
  }

  main_exec_path[len] = '\0';

  main_exec = strrchr(main_exec_path, '/');
  main_exec = main_exec ? main_exec + 1 : main_exec_path;

  return true;
}

const char *process_exe_path() {
  populate_main_exec_path();
  return main_exec_path;
}

const char *process_exe() {
  populate_main_exec_path();
  return main_exec;
}

args_t *process_get_args(void) {
  if (process_args.argc <= 0) {
    return NULL;
  }

  return &process_args;
}

static void update_policies() {
  DD_STAGE(PROCESS_UPDATE_POLICIES);

  wls_set_process_exe(process_exe());
  wls_set_process_exe_full_path(process_exe_path());
  // the value is ignored, but we need to set it to ensure the evaluator is registered
  wls_set_process_argv("");
}

char *process_main_exec_path(void) {
  return main_exec_path;
}

void set_process_args(args_t args) {
  process_args = args;
}

void extract_argv_argc() {
  DD_STAGE(PROCESS_EXTRACT_ARGV_ARGC);
  if (process_args.argc != PROCESS_ARGS_UNINITIALIZED) {
    return;
  }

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

  ssize_t argc_max_res = sysconf(_SC_ARG_MAX);
  // According to https://man7.org/linux/man-pages/man3/sysconf.3.html#RETURN_VALUE this happens in
  // two cases Either there is an error, in which case ERRNO is non zero Or if the limit is
  // indererminate, in which case ERRNO is unchanged In practice the second case shoulnd't happen
  // because the specs requires that ARG_MAX is smaller than 1/4 of the stack size
  if (argc_max_res == -1) {
    process_args.argc = PROCESS_ARGS_ERROR;
    TELEMETRY_INCR("inject.anomaly", "reason:failed_to_determine_argc_max");
    return;
  }

  result res = read_args(&process_args, (int)argc_max_res);
  if (!is_ok(res)) {
    process_args.argc = PROCESS_ARGS_ERROR;
    TELEMETRY_INCR("inject.anomaly", "reason:failed_to_read_args");

    DD_LOG_ERROR("BOUM BOUM BOUM: %s", res.msg);

    return;
  }
}

#define ARGS_SCAN_MEMORY_LIMIT 0x10000
#define ARGS_SCAN_AUXV_ENTRIES_MIN 5
#define ARGS_SCAN_AUXV_ENTRIES_MAX 32
#define ARGS_SCAN_AUXV_VALID_TYPE_MAX (AT_MINSIGSTKSZ + 10)
#define ARGS_SCAN_STACK_DOWN_AUXV 1000
#define ARGS_SCAN_STACK_DOWN_ENVP 1000

// https://lwn.net/Articles/631631/
result read_args(args_t *args, int argc_max) {
  unsigned long rnd = getauxval(AT_RANDOM);
  if (rnd == 0) {
    return error_msg("failed to find AT_RANDOM");
  }

  unsigned long search_start = (rnd) & ~0xFUL;
  unsigned long search_end = (rnd - ARGS_SCAN_MEMORY_LIMIT) & ~0xFUL;

  Elf64_auxv_t *auxv = NULL;

  // Walk up the memory (decreasing) until we encounter the auxv entry of type AT_RANDOM whose value
  // is rnd
  for (unsigned long addr = search_start; addr > search_end; addr -= sizeof(uint64_t)) {
    Elf64_auxv_t *candidate = (Elf64_auxv_t *)addr;
    if (candidate[0].a_type == AT_RANDOM && candidate[0].a_un.a_val == rnd) {
      // Heuristic to find the first auxv entry
      // We also make sure we have at least 5 auxv entries that looks valid
      Elf64_auxv_t *auxv_start = candidate;
      int count = 1;
      for (int i = 1; i < ARGS_SCAN_AUXV_ENTRIES_MAX; i++) {
        if (candidate[-i].a_type <= ARGS_SCAN_AUXV_VALID_TYPE_MAX) {
          auxv_start = &candidate[-i];
          count++;
        } else {
          break;
        }
      }

      if (count < ARGS_SCAN_AUXV_ENTRIES_MIN) {
        DD_LOG_ERROR(
            "expected at least %d auxv entries, found %d", ARGS_SCAN_AUXV_ENTRIES_MIN, count
        );
        return error_msg("not enough valid auxv entries");
      }
      auxv = auxv_start;
      break;
    }
  }

  if (!auxv) {
    return error_msg("failed to find auxv in stack");
  }

  DD_LOG_DEBUG("found auxv AT_RANDOM in stack");

  // Macro pour descendre dans la stack en cherchant une condition
#define SCAN_STACK_DOWN(condition, max_steps, error_message)                                       \
  do {                                                                                             \
    int limit = (max_steps);                                                                       \
    while (ptr && (condition) && limit >= 0) {                                                     \
      ptr--;                                                                                       \
      limit--;                                                                                     \
    }                                                                                              \
    if ((condition) || limit <= 0) {                                                               \
      return error_msg(error_message);                                                             \
    }                                                                                              \
  } while (0)

  uint64_t *ptr = (uint64_t *)auxv;

  // Look for the NULL after envp
  SCAN_STACK_DOWN(*ptr != 0, ARGS_SCAN_STACK_DOWN_AUXV, "expected NULL after envp");

  ptr--;
  SCAN_STACK_DOWN(*ptr != 0, ARGS_SCAN_STACK_DOWN_ENVP, "expected NULL after argv");

  ptr--;
  SCAN_STACK_DOWN(*ptr > (uint64_t)argc_max, argc_max, "expected NULL after argv");

  int argc = (int)*ptr;
  ptr++;
  char **argv = (char **)ptr;

  // Sanity check
  if (argc <= 0 || argc > argc_max) {
    return error_msg("invalid argc");
  }

  args->argc = argc;
  args->argv = argv;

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

bool execv_self(void) {
  char pid[8] = {0};
  snprintf(pid, sizeof(pid), "%d", getpid());

  DD_LOG_DEBUG("re-exec required");

  args_t *args = process_get_args();
  if (!args) {
    DD_LOG_ERROR("cannot re-exec, failed to identify process args");
    TELEMETRY_INCR("inject.error", "reason:failed_to_find_argv");
    return false;
  }
  setenv(DD_FORCE_EXECV_ENVAR, pid, 1);

  // Run the rexec
  execv(process_main_exec_path(), args->argv);

  // If execv returns, there was an error
  DD_LOG_ERROR("cannot re-exec, returned from execv");
  TELEMETRY_INCR("inject.error", "reason:execv_self_execv");
  return false;
}

bool process_init(void) {
  DD_STAGE(PROCESS_INIT);

  environ_bkp = environ;
  populate_main_exec_path();
  extract_argv_argc();
  update_policies();
  return true;
}

void process_teardown(void) {
  process_args.argv = NULL;
  process_args.argc = PROCESS_ARGS_UNINITIALIZED;
  main_exec_path[0] = '\0';
  main_exec = NULL;
}
