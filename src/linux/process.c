#define _GNU_SOURCE
#include <libgen.h>
#include <limits.h>
#include <stdio.h>
#include <sys/auxv.h>
#include <sys/resource.h>
#include <unistd.h>

#include <dd/crashtracker.h>
#include <dd/inject.h>
#include <dd/log.h>
#include <dd/proc_pid_maps.h>
#include <dd/process.h>
#include <dd/strings.h>
#include <dd/telemetry.h>
#include <dd/workload_selection.h>

#define PROC_FS_EXE "/proc/self/exe"

// environ is a pointer to the process's environment.
extern char **environ;
// environ_bkp is a copy of the process's original environment.
// Changes to the process environment using e.g. setenv can result in
// a new environ pointer, meaning we can no longer use it to find argv.
// We backup the original environment pointer early in the init procedure
// in order to ensure we can find argv when we need to.
static char **environ_bkp;

static const char *auxv_exe;

static args_t process_args = {.argc = 0, .argv = NULL, .status = PROCESS_ARGS_UNINITIALIZED};

typedef struct stack_region {
  void *low;
  void *high;
} stack_region_t;

#define COMMAND_LINE_MAX 4096

static char main_exec_path[PATH_MAX];
static const char *main_exec = NULL;  // main executable name, e.g. "myapp"
static char command_line_buf[COMMAND_LINE_MAX];

const args_t *read_args();
bool is_environ_original_envp();

static bool populate_main_exec_path() {
  DD_STAGE(PROCESS_POPULATE_MAIN_EXEC_PATH);
  if (main_exec_path[0]) {
    return true;
  }

  auxv_exe = (const char *)getauxval(AT_EXECFN);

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

const args_t *process_get_args(void) {
  read_args();
  if (process_args.status != PROCESS_ARGS_PARSED) {
    return NULL;
  }

  return &process_args;
}

const char *process_main_exec_path(void) {
  populate_main_exec_path();
  return main_exec_path;
}

void set_process_args(args_t args) {
  process_args = args;
}

const char *process_get_command_line(void) {
  const args_t *args = process_get_args();

  command_line_buf[0] = '\0';
  for (int i = 0; i < args->argc; i++) {
    strcat(command_line_buf, args->argv[i]);

    if (i < args->argc - 1) {
      strcat(command_line_buf, " ");
    }
  }

  return command_line_buf;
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
__attribute__((no_sanitize("address"))) const args_t *read_args() {
  DD_STAGE(PROCESS_EXTRACT_ARGV_ARGC);

  if (process_args.status != PROCESS_ARGS_UNINITIALIZED) {
    return &process_args;
  }

  if (!is_environ_original_envp()) {
    DD_LOG_DEBUG("Environ does not seem to be on the stack, we're aborting");
    TELEMETRY_INCR("inject.anomaly", "reason:failed_to_read_args_environ_not_on_stack");
    process_args.status = PROCESS_ENVIRON_IS_BAD;
    return &process_args;
  }

  // we want search_ptr to point to the latest char* in argv, it is guarenteed to have at least one
  // ptr in argv to represent the executed file.
  void **search_ptr = (void **)environ_bkp - 2;

  int argv_count = 0;

  ssize_t argc_max_res = sysconf(_SC_ARG_MAX);
  // According to https://man7.org/linux/man-pages/man3/sysconf.3.html#RETURN_VALUE this happens in
  // two cases Either there is an error, in which case ERRNO is non zero Or if the limit is
  // indererminate, in which case ERRNO is unchanged In practice the second case shoulnd't happen
  // because the specs requires that ARG_MAX is smaller than 1/4 of the stack size
  if (argc_max_res == -1) {
    process_args.argc = 0;
    process_args.status = PROCESS_ARGS_MAX_ERROR;
    DD_LOG_DEBUG("failed to determine argc max");
    TELEMETRY_INCR("inject.anomaly", "reason:failed_to_determine_argc_max");
    return &process_args;
  }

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
  while (
      (((size_t *)search_ptr) && *((size_t *)search_ptr) > (size_t)argc_max_res &&
       argv_count < argc_max_res)
  ) {
    search_ptr--;
    argv_count++;
  }

  process_args.argc = *((int *)search_ptr);
  if (argv_count != process_args.argc) {
    process_args.status = PROCESS_ARGS_MISSMATCH_ERROR;
    DD_LOG_DEBUG(
        "Something bad happened while trying to parse argc & argv,\n \
            argc doesn't agree with the difference between **environ and **search_ptr"
    );
    return &process_args;
  }
  process_args.argv = ((char **)search_ptr + 1);
  process_args.status = PROCESS_ARGS_PARSED;
  return &process_args;
}

bool execv_self(void) {
  char pid[8] = {0};
  snprintf(pid, sizeof(pid), "%d", getpid());

  DD_LOG_DEBUG("re-exec required");

  const args_t *args = process_get_args();
  if (!args) {
    DD_LOG_DEBUG("cannot re-exec, failed to identify process args");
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

/**
 * @brief We check if the environ_bkp we made early in the process_init stage
 * is on the stack, we do that by comparing a known to be on the stack ptr (getauxval(AT_EXECFN))
 *     ------------------------------------------------------------- 0x7fff6c845000
     0x7fff6c844ff8: 0x0000000000000000
            _  4fec: './stackdump\0'                      <------+
      env  /   4fe2: 'ENVVAR2=2\0'                               |    <----+
           \_  4fd8: 'ENVVAR1=1\0'                               |   <---+ |
           /   4fd4: 'two\0'                                     |       | |     <----+
     args |    4fd0: 'one\0'                                     |       | |    <---+ |
           \_  4fcb: 'zero\0'                                    |       | |   <--+ | |
               3020: random gap padded to 16B boundary           |       | |      | | |
    - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -|       | |      | | |
               3019: 'x86_64\0'                        <-+       |       | |      | | |
     auxv      3009: random data: ed99b6...2adcc7        | <-+   |       | |      | | |
     data      3000: zero padding to align stack         |   |   |       | |      | | |
    . . . . . . . . . . . . . . . . . . . . . . . . . . .|. .|. .|       | |      | | |
               2ff0: AT_NULL(0)=0                        |   |   |       | |      | | |
               2fe0: AT_PLATFORM(15)=0x7fff6c843019    --+   |   |       | |      | | |
               2fd0: AT_EXECFN(31)=0x7fff6c844fec      ------|---+       | |      | | |
               2fc0: AT_RANDOM(25)=0x7fff6c843009      ------+           | |      | | |
      ELF      2fb0: AT_SECURE(23)=0                                     | |      | | |
    auxiliary  2fa0: AT_EGID(14)=1000                                    | |      | | |
     vector:   2f90: AT_GID(13)=1000                                     | |      | | |
    (id,val)   2f80: AT_EUID(12)=1000                                    | |      | | |
      pairs    2f70: AT_UID(11)=1000                                     | |      | | |
               2f60: AT_ENTRY(9)=0x4010c0                                | |      | | |
               2f50: AT_FLAGS(8)=0                                       | |      | | |
               2f40: AT_BASE(7)=0x7ff6c1122000                           | |      | | |
               2f30: AT_PHNUM(5)=9                                       | |      | | |
               2f20: AT_PHENT(4)=56                                      | |      | | |
               2f10: AT_PHDR(3)=0x400040                                 | |      | | |
               2f00: AT_CLKTCK(17)=100                                   | |      | | |
               2ef0: AT_PAGESZ(6)=4096                                   | |      | | |
               2ee0: AT_HWCAP(16)=0xbfebfbff                             | |      | | |
               2ed0: AT_SYSINFO_EHDR(33)=0x7fff6c86b000                  | |      | | |
    . . . . . . . . . . . . . . . . . . . . . . . . . . . . . . .        | |      | | |
               2ec8: environ[2]=(nil)                                    | |      | | |
               2ec0: environ[1]=0x7fff6c844fe2         ------------------|-+      | | |
               2eb8: environ[0]=0x7fff6c844fd8         ------------------+        | | |
               2eb0: argv[3]=(nil)                                                | | |
               2ea8: argv[2]=0x7fff6c844fd4            ---------------------------|-|-+
               2ea0: argv[1]=0x7fff6c844fd0            ---------------------------|-+
               2e98: argv[0]=0x7fff6c844fcb            ---------------------------+
     0x7fff6c842e90: argc=3

    Taken from: https://lwn.net/Articles/631631/ (How programs get run: ELF binaries)
 *
 * @return true
 * @return false
 */
bool is_environ_original_envp(void) {
  stack_region_t stack_region = {.low = 0, .high = (void *)getauxval(AT_EXECFN)};

  if (!stack_region.high) {
    DD_LOG_DEBUG("Could not get stack top");
    return false;
  }

  struct rlimit rl;
  if (getrlimit(RLIMIT_STACK, &rl) != 0) {
    DD_LOG_DEBUG("Could not get RLIMIT_STACK!");
    return false;
  }

  if (rl.rlim_cur == RLIM_INFINITY || (uintptr_t)rl.rlim_cur > (uintptr_t)stack_region.high) {
    // if the stack is unlimited, or the max is larger than available (prevent underflow) we'll set
    // low to zero.
    stack_region.low = (void *)0;
  } else {
    stack_region.low = (void *)((uintptr_t)stack_region.high - (uintptr_t)rl.rlim_cur);
  }

  if ((uintptr_t)environ_bkp < (uintptr_t)stack_region.low ||
      (uintptr_t)environ_bkp > (uintptr_t)stack_region.high) {
    DD_LOG_DEBUG(
        "environ seems to be not on the stack, probably something was loaded before us, not safe "
        "to preload!"
    );
    return false;
  }

  return true;
}

static void update_policies() {
  DD_STAGE(PROCESS_UPDATE_POLICIES);
  DD_LOG_DEBUG("process_exe: '%s'", process_exe());
  wls_set_process_exe(process_exe());
  wls_set_process_exe_full_path(process_exe_path());
  char cwd[PATH_MAX];
  if (getcwd(cwd, sizeof(cwd)) != NULL) {
    wls_set_process_cwd(cwd);
  }

  // the value is ignored, but we need to set it to ensure the evaluator is registered
  wls_set_process_argv("");
  wls_set_process_argv_0(process_args.argc >= 1 ? process_args.argv[0] : "");
  wls_set_process_argv_1(process_args.argc >= 2 ? process_args.argv[1] : "");
  wls_set_process_argv_2(process_args.argc >= 3 ? process_args.argv[2] : "");
  wls_set_process_argv_3(process_args.argc >= 4 ? process_args.argv[3] : "");
  wls_set_process_argv_4(process_args.argc >= 5 ? process_args.argv[4] : "");
  wls_set_process_argv_5(process_args.argc >= 6 ? process_args.argv[5] : "");
  wls_set_process_argv_n(process_args.argc >= 1 ? process_args.argv[process_args.argc - 1] : "");
}

bool process_init(void) {
  DD_STAGE(PROCESS_INIT);

  populate_main_exec_path();

  environ_bkp = environ;
  // bail early if we can't find environ
  if (!is_environ_original_envp()) {
    return false;
  }

  // Populate process_args so update_policies() can set WLS argv evaluators
  read_args();

  // NOTE: now it's safe to do whatever you want with the environment variables.
  update_policies();

  DD_LOG_DEBUG("Main executable path: '%s'", process_main_exec_path());

  return true;
}

void process_teardown(void) {
  process_args.argv = NULL;
  process_args.status = PROCESS_ARGS_UNINITIALIZED;
  main_exec_path[0] = '\0';
  main_exec = NULL;
}
