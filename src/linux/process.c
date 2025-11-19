#define _GNU_SOURCE
#include <fcntl.h>
#include <libgen.h>
#include <limits.h>
#include <stdio.h>
#include <unistd.h>

#include <dd/crashtracker.h>
#include <dd/inject.h>
#include <dd/log.h>
#include <dd/proc_pid_maps.h>
#include <dd/process.h>
#include <dd/telemetry.h>
#include <dd/workload_selection.h>
#include "process.h"

#define PROC_FS_EXE "/proc/self/exe"

typedef enum {
  PROCESS_ARGS_UNINITIALIZED = -1,
  PROCESS_ARGS_ERROR = -2,
} process_args_result_t;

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

args_t *process_get_args() {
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

char *process_main_exec_path() {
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

  if (!is_ok(read_args(&process_args))) {
    process_args.argc = PROCESS_ARGS_ERROR;
    TELEMETRY_INCR("inject.anomaly", "reason:failed_to_read_args");
    return;
  }
}

#define CMDLINE_BUF_SIZE 65536
static char g_cmdline_buf[CMDLINE_BUF_SIZE];

#ifndef MAX_ARGV
#define MAX_ARGV 4096
#endif
static char *g_argv_buf[MAX_ARGV];

static ssize_t read_full(int fd, char *buf, size_t maxlen) {
  size_t total = 0;
  while (total < maxlen) {
    ssize_t n = read(fd, buf + total, maxlen - total);
    if (n > 0) {
      total += (size_t)n;
    } else if (n == 0) {
      break;  // EOF
    } else {
      if (errno == EINTR)
        continue;
      return -1;  // error
    }
  }
  return (ssize_t)total;
}

result read_args(args_t *args) {
  int fd = open("/proc/self/cmdline", O_RDONLY | O_CLOEXEC);
  if (fd < 0) {
    return error_msg("Failed to open /proc/self/cmdline");
  }

  ssize_t n = read_full(fd, g_cmdline_buf, CMDLINE_BUF_SIZE - 1);
  int saved_errno = errno;
  close(fd);

  if (n <= 0) {
    errno = saved_errno;
    return error_msg("Failed to read /proc/self/cmdline");
  }

  g_cmdline_buf[n] = '\0';  // defensive

  int argc = 0;
  char *p = g_cmdline_buf;
  char *end = g_cmdline_buf + n;

  while (p < end && argc < MAX_ARGV) {
    g_argv_buf[argc++] = p;

    /* Skip until the next \0 */
    while (p < end && *p != '\0') {
      p++;
    }
    p++;  // skip the \0
  }

  g_argv_buf[argc] = NULL;

  args->argc = argc;
  args->argv = g_argv_buf;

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

bool execv_self() {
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

bool process_init() {
  DD_STAGE(PROCESS_INIT);

  environ_bkp = environ;
  populate_main_exec_path();
  extract_argv_argc();
  update_policies();
  return true;
}
