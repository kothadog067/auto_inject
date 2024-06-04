#define _GNU_SOURCE
#include <ctype.h>
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <signal.h>
#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/time.h>
#include <sys/types.h>
#include <sys/wait.h>
#include <unistd.h>

#include "util.h"
#include "vendor/cmp-20/cmp.h"

#ifndef SYS_execve
#if __x86_64__
// Valid for x64; when we do ARM64 support, need to set to 221 for that arch
// https://chromium.googlesource.com/chromiumos/docs/+/master/constants/syscalls.md#cross_arch-numbers
#define SYS_execve 59
#elif __aarch64__
#define SYS_execve 221
#else
#error unknown architecture
#endif
#endif

#define STR(x) #x
#define LOG_LOCATION_IDENTIFIER() STR(__FILE__) ":" STR(__LINE__)

// INSTALL_PATH is the installation path defined as a build flag.
// Defaults to /opt/datadog/apm
#ifndef INSTALL_PATH
#define INSTALL_PATH "/opt/datadog/apm"
#endif

#define PROCESS_BINARY_PATH INSTALL_PATH "/inject/process"

#define DD_INSTRUMENT_SERVICE_WITH_APM_ENV "DD_INSTRUMENT_SERVICE_WITH_APM="
#define DD_APM_INSTRUMENTATION_DEBUG_ENV "DD_APM_INSTRUMENTATION_DEBUG="

#define DD_DEBUG(exec_ctx, msg, ...)                                         \
  if (exec_ctx.debug) {                                                      \
    fprintf(stderr, "[" STR(LOG_LOCATION_IDENTIFIER()) "]: " msg __VA_OPT__( \
                        , ) __VA_ARGS__);                                    \
  }

struct dd_preload_exec_context {
  const char *path;
  char *const *argv;
  char *const *envp;
  bool debug;
} typedef dd_preload_exec_context;

typedef size_t (*execve_func_t)(const char *filename, char *const argv[],
                                char *const envp[]);

// Computes ths length or a nil-terminated char[][]
static int dd_preload_array_len(char *const *array);

// dd_preload_cut_prefix takes two nil-terminated strings, and return
// the part of str without the prefix if it is found
static const char *dd_preload_cut_prefix(const char *prefix, const char *str);

static bool dd_preload_is_falsy(const char *str);

static bool dd_preload_read_env(dd_preload_exec_context *ctx);

static bool dd_preload_timed_wait(void);

static int dd_preload_set_read_pipe_non_block(int read_pipe);

// spawn a new process and returns either:
// * It's pid if the return vaalue is positive
// * A negative number in case of error
// out_stdout_pipe contains the read end of the spawned process stdout
static pid_t dd_preload_spawn_command(dd_preload_exec_context ctx,
                                      const char *path, char *const *argv,
                                      char *const *envp, int *out_stdout_pipe);

struct dd_preload_process_res {
  char *path;
  char **argv;
  char **envp;
} typedef dd_preload_process_res;

// dd_preload_read_inject_process_out reads and decodes the message-pack output
// from the
static int dd_preload_read_inject_process_out(int read_pipe,
                                              dd_preload_process_res *out_res);

static int dd_preload_process_execve(dd_preload_exec_context ctx);

static void dd_preload_spaw_child(dd_preload_exec_context ctx, const char *path,
                                  char *const argv[], char *const envp[],
                                  int stdout_pipes[2]);

static char *const *dd_preload_inject_process_argv(dd_preload_exec_context ctx);

static int old_execve(const char *path, char *const argv[], char *const envp[]);

static void dd_preload_free_nil_terminated_array(char **array);

static bool dd_preload_cmp_read_messagepack_bin_array(cmp_ctx_t *cmp_ctx,
                                                      char ***array);

bool dd_preload_cmp_read_messagepack_bin(cmp_ctx_t *cmp_ctx, char **str);
