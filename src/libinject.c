/**
 * This code will potentially be loaded and run in all processes a
 * hundred thousand hosts.
 *
 * We need to be extra carreful to not introduce or vulnerabilities
 * or bugs. To ensure safety, we need to enforce a few rules:
 *
 * ## 1. Sybmol visibility:
 *
 * Since we are using LD_PRELOAD, we need to make sure the flag `-fvisibility=hidden` is set in the
 * Makefile - this will ensure no exported symbols will 'hijack' other symbols. In case we do want
 * to hijack\hook a symbol we can explicitly change the symbol's visibility to `default` by adding
 * the following `__attribute__((visibility("default")))`
 *
 * ## 2. Memory Safety:
 *
 * C arrays are dangerous because of out-of-bound access.
 *
 * - We should restrict the use of null-terminated char* as much as possible.
 *
 * - All arrays passed as parameters or returned should have an extra size_t
 *   length parameter attached.
 *
 * - All indexing should either:
 *   (1) have a check for the array length associated,
 *                        - or -
 *   (2) have a comment explaining why this is valid.
 *
 * ## 3. Error Handling:
 *
 * Obviously, not handling errors correctly causees logic bugs and unexpected
 * behaviours.
 *
 * - All functions producing errors that need to be handled should take a
 *   `ctx_x *ctx` as a first parameter.
 *
 * - Every time a function uses `ctx_x *ctx`, we must check the error flag.
 */

#define _GNU_SOURCE
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <inttypes.h>
#include <limits.h>
#include <signal.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/syscall.h>
#include <sys/time.h>
#include <sys/types.h>
#include <time.h>
#include <unistd.h>
#include <wait.h>

#include <dd/inject.h>
#include <dd/memfd.h>

#include "lang/dotnet/dotnet.h"
#include "lang/jvm/jvm.h"
#include "lang/nodejs/nodejs.h"
#include "lang/php/php.h"
#include "lang/python/python.h"
#include "lang/ruby/ruby.h"

#define debug_print_pre(ctx)                                                                       \
  {                                                                                                \
    debug_print(ctx, "[datadog_preload_hook] ");                                                   \
  }

#define debug_print(ctx, ...)                                                                      \
  {                                                                                                \
    if ((ctx)->is_debug) {                                                                         \
      fprintf(stderr, __VA_ARGS__);                                                                \
    }                                                                                              \
  }

#define debug_println(ctx, ...)                                                                    \
  {                                                                                                \
    debug_print_pre(ctx);                                                                          \
    debug_print(ctx, __VA_ARGS__);                                                                 \
    debug_print(ctx, "\n");                                                                        \
  }

// 64KiB
#define PROCESSING_OUT_BUF_SIZE 65536

#define PROCESS_CMD_TIMEOUT_EXIT_CODE 52

// 8Mib
#define MAX_ENVP_STACK_DIFFERENCE 8388608

#define DD_FORCE_EXECV_ENVAR "DD_INTERNAL_FORCE_EXECV"
#define PROC_FS_EXE "/proc/self/exe"

#define BACKUP_ENVIRON(orig, bkp)                                                                  \
  {                                                                                                \
    bkp = orig;                                                                                    \
  }

// clang-format off
const language_operations *languages[] = {
    &python_operations,
    &nodejs_operations,
    &jvm_operations,
    &php_operations,
    &ruby_operations,
    &dotnet_operations // as dotnet is the slowest, let's keep it last :)
};
// clang-format on

extern char **environ;
char **environ_bkp;

typedef struct ctx_t {
  int is_debug;       // debug flag
  int is_error;       // error flag, not zero if we encountered an error
  const char *error;  // a static string describing the error
} ctx_t;

typedef struct args {
  size_t argc;
  char **argv;
  char **envp;
} args_t;

args_t ctx_args = {0};

void ctx_set_errno(ctx_t *ctx) {
  ctx->is_error = 1;
  ctx->error = strerror(errno);
}

// Checks that original envrion pointer points to the original envp array.
//
// This arrays is at the base of the stack, so we compare the current frame pointer with the value
// of environ. If environ is at a higher adress than the frame pointer, within 8Mib (the default
// stack size) we consider that it is very likely the original one.
//
// In practice, if the env variables are changed, a new env char is allocated, and the heap is
// placed at a lower adress than the stacks.
static int is_environ_original_envp(void) {
  size_t fp = (size_t)__builtin_frame_address(0);
  size_t environ_p = (size_t)environ_bkp;
  // if environ points to a lower adress than the current stack frame or more than 8Mib before
  // consider it no longer points to the original envp array
  return environ_p > fp && environ_p - fp < MAX_ENVP_STACK_DIFFERENCE;
}

static void populate_args(ctx_t *ctx) {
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
  size_t **search_ptr = (size_t **)environ_bkp - 2;

  ssize_t argc_max_res = sysconf(_SC_ARG_MAX);
  // According to https://man7.org/linux/man-pages/man3/sysconf.3.html#RETURN_VALUE this happens in
  // two cases Either there is an error, in which case ERRNO is non zero Or if the limit is
  // indererminate, in which case ERRNO is unchanged In practice the second case shoulnd't happen
  // because the specs requires that ARG_MAX is smaller than 1/4 of the stack size
  if (argc_max_res == -1) {
    ctx_set_errno(ctx);
    return;
  }
  size_t argc_max = argc_max_res;

  size_t argv_count = 0;

  /**
   * We are tracing back `argv` (an array of `char*`) all the way back to `argc`.
   * To ensure we don't accidentally trace too far, we limit it to known values:
   * `(size_t)*(search_ptr)` should eventually point to `argc`,
   * so we make sure that at any given point, the value we get after dereferencing the
   * pointer is below the maximum argument count the system supports (`_SC_ARG_MAX`).
   * We also ensure that the number of pointers in the array is less than the maximum supported
   * argument count.
   */
  while ((size_t)*(search_ptr) > argc_max && argv_count < argc_max) {
    search_ptr--;
    argv_count++;
  }
  ctx_args.argc = *((int *)search_ptr);
  if ((size_t)argv_count != ctx_args.argc) {
    ctx->error =
        "Something bad happened while trying to parse argc & argv,\n \
            argc doesn't agree with the difference between **environ and **search_ptr";
    ctx->is_error = 1;
    return;
  }
  ctx_args.argv = ((char **)search_ptr + 1);
}

static void debug_print_args(ctx_t *ctx) {
  for (size_t i = 0; i < ctx_args.argc; i++) {
    debug_println(ctx, "argv[%lu]: '%s'\n", i, ctx_args.argv[i]);
  }
}

// str should be null terminated
static int is_falsy(const char *str) {
  return strcmp(str, "false") == 0 || strcmp(str, "FALSE") == 0 || strcmp(str, "0") == 0 ||
         strcmp(str, "n") == 0 || strcmp(str, "N") == 0;
}

static int is_debug(void) {
  const char *debug_env = getenv("DD_APM_INSTRUMENTATION_DEBUG");
  return debug_env != NULL && !is_falsy(debug_env);
}

static int is_enabled(void) {
  const char *enabled_env = getenv("DD_INSTRUMENT_SERVICE_WITH_APM");
  return enabled_env == NULL || !is_falsy(enabled_env);
}

static int is_trace_enabled(void) {
  const char *enabled_env = getenv("DD_TRACE_PROCESS");
  return enabled_env != NULL && !is_falsy(enabled_env);
}

static void setup_child_process_std_fds(ctx_t *ctx, int stdout_pipes[2]) {
  int res = 0;

  // stdout_pipes is of length 2
  int pipe_reader = stdout_pipes[0], pipe_writer = stdout_pipes[1];
  res = close(pipe_reader);
  if (res < 0) {
    ctx_set_errno(ctx);
    return;
  }

  // Close STDIN in order to make sure we don't inadvertantly read from it in the go code
  // and interact with the injected process
  res = close(STDIN_FILENO);
  if (res < 0) {
    ctx_set_errno(ctx);
    return;
  }

  // Setup the pipe writer as STDOUT
  res = dup2(pipe_writer, STDOUT_FILENO);
  if (res < 0) {
    ctx_set_errno(ctx);
    return;
  }

  // If we are not in debug mode, drop STDERR by directing it to /dev/null
  if (!ctx->is_debug) {
    int devnull_fd = open("/dev/null", O_RDONLY);
    if (devnull_fd < 0) {
      ctx_set_errno(ctx);
      return;
    }
    res = dup2(devnull_fd, STDERR_FILENO);
    if (res < 0) {
      ctx_set_errno(ctx);
      return;
    }
  }
}

static void setup_and_execv_go_bin(ctx_t *ctx, char *file, char **args, int stdout_pipes[2]) {
  int res = 0;

  setup_child_process_std_fds(ctx, stdout_pipes);
  if (ctx->is_error) {
    return;
  }

  setenv("DD_INSTRUMENT_SERVICE_WITH_APM", "false", 1);
  setenv("DD_TRACE_PROCESS", "false", 1);

  res = execv(file, args);
  if (res < 0) {
    ctx_set_errno(ctx);
    return;
  }
}

// buf_t contains a char* which is valid over the associated length
// The data can be either owned, in which case i needs to be free-d after use
// or a slice of another buffer.
typedef struct buf_t {
  char *data;
  size_t len;
} buf_t;

static char buf_get(ctx_t *ctx, buf_t buf, size_t idx) {
  if (idx >= buf.len) {
    ctx->is_error = 1;
    ctx->error = "out of bound buffer access";
    return 0;
  }
  return buf.data[idx];
}

static char *buf_slice(ctx_t *ctx, buf_t buf, size_t idx, size_t slice_len) {
  if (idx + slice_len > buf.len) {
    ctx->is_error = 1;
    ctx->error = "out of bound buffer slice";
    return NULL;
  }
  return &buf.data[idx];
}

// read_to_end reads from the buffer and returns a variable size buffer.
// It reads until it reaches EOF, or the first error and returns what it has read until then.
// The buffer capacity is doubled everytime length reaches capacity.
//
// In particular, it is interrupted by EINTR, and never returns an error
static void read_to_end(int reader_fd, buf_t *process_out) {
  size_t buf_capacity = process_out->len, buf_len = 0;
  char *buf = process_out->data;

  while (1) {
    // No underflow, len is always less than cap
    size_t leftover_capacity = buf_capacity - buf_len;

    ssize_t bytes_read = read(reader_fd, &buf[buf_len], leftover_capacity);
    if (bytes_read <= 0) {
      // Either we received an error while reading or we hit EOF
      break;
    }
    buf_len += bytes_read;
    if (buf_capacity == buf_len) {
      // We have reached max capacity
      break;
    }
  }
  // Set the buffer len to be the amount of data we read
  process_out->len = buf_len;
  return;
}

static void spawn_do_child(ctx_t *ctx, char *file, char **args, int pipes[2]) {
  setup_and_execv_go_bin(ctx, file, args, pipes);
  debug_println(ctx, "executing the inject process failed");
  if (ctx->is_error) {
    debug_println(ctx, "error: %s", ctx->error ? ctx->error : "error is missing");
  } else {
    debug_println(ctx, "no error flag set ???");
  }
}

static void spawn_do_parent(ctx_t *ctx, buf_t *process_out, int pipes[2], pid_t child_pid) {
  int res = 0;
  // pipes length is 2
  int pipe_reader = pipes[0], pipe_writer = pipes[1];
  res = close(pipe_writer);
  if (res < 0) {
    ctx_set_errno(ctx);
    close(pipe_reader);
    return;
  }

  read_to_end(pipe_reader, process_out);
  debug_println(ctx, "done waiting!");

  res = close(pipe_reader);
  if (res < 0) {
    debug_println(ctx, "failed to close read end of the pipe");
    ctx->is_error = 1;
    return;
  }

  int fork_status = 0;
  res = waitpid(child_pid, &fork_status, 0);
  if (res < 0) {
    debug_println(ctx, "failed to wait on inject process");
    ctx->is_error = 1;
    return;
  }
  if (WIFEXITED(fork_status)) {
    int exit_status = WEXITSTATUS(fork_status);
    if (exit_status != 0) {
      debug_println(ctx, "inject process exited with error %d", exit_status);
      // We don't want to set the error flag if the error code is the one used by the timeout.
      //
      // This case is going to happen most of the time because the inject process timed out
      // But since the only and last blocking operation is sending telmetry, we will have received
      // injection commands properly, before hitting the timeout.
      // So we just log the error without bubbling it up, and will try to parse the output of the
      // inject process.
      if (exit_status != PROCESS_CMD_TIMEOUT_EXIT_CODE) {
        ctx->is_error = 1;
        ctx->error = "inject process error";
      }
      return;
    }
  } else if (WIFSIGNALED(fork_status)) {
    debug_println(ctx, "inject process killed by signal %d", WTERMSIG(fork_status));
    ctx->is_error = 1;
    ctx->error = "inject process error";
    return;
  }
}

#ifndef INSTALL_PATH
#error "INSTALL_PATH is not set."
#endif

#define PROCESS_PATH INSTALL_PATH "/inject/process"
#define INJECT_PROCESS_CMD "inject"
#define MUSL_LIBC "musl"

#define BUF_LIBC_VERSION 32
static const char *get_libc_version(void) {
  static char buffer[BUF_LIBC_VERSION];
  if (confstr(_CS_GNU_LIBC_VERSION, buffer, sizeof(buffer)) > 0) {
    return buffer;
  }
  return MUSL_LIBC;
}

static inline void print_cmdline(ctx_t *ctx, size_t argc, char **argv) {
  debug_print_pre(ctx);
  debug_print(ctx, "executing: '");
  for (size_t i = 0; i < argc; i++) {
    if (argv[i]) {
      debug_print(ctx, "%s ", argv[i]);
    }
  }
  debug_print(ctx, "'\n");
}

#define VERSION_STRING_PATTERN "MMM.mmm.ppp"

static void spawn_with_stdout(ctx_t *ctx, buf_t *process_out, char *command) {
  char *path = (char *)PROCESS_PATH;
  const char *language = "";  // Static language string
  char version[sizeof(VERSION_STRING_PATTERN)] = {0};
  int res;

  for (size_t ix = 0; ix < ARRAY_LENGTH(languages); ix++) {
    if (!languages[ix]->is_match()) {
      continue;
    }

    debug_println(ctx, "Detected languge: %s", languages[ix]->codename);
    language = languages[ix]->codename;
    if (write_data_to_memfd(MEMFD_LANGUAGE_DETECT_FILENAME, language) < 0) {
      debug_println(ctx, "error writing language to memfd")
    } else {
      debug_println(ctx, "wrote language to memfd file");
    }
    if (languages[ix]->get_version_string((char *)&version, sizeof(version))) {
      debug_println(ctx, "%s version: %s", languages[ix]->codename, version);
      break;
    }
  }

  char *args[6] = {
      path, command, (char *)get_libc_version(), (char *)language, (char *)version, NULL,
  };

  res = 0;
  int pipes[2] = {0};
  res = pipe(pipes);
  if (res < 0) {
    ctx_set_errno(ctx);
    return;
  }

  if (ctx->is_debug) {
    print_cmdline(ctx, ARRAY_LENGTH(args), args);
  }

  pid_t child_pid = fork();
  if (child_pid < 0) {
    ctx_set_errno(ctx);
    return;
  }
  if (child_pid == 0) {
    // We are the child
    spawn_do_child(ctx, path, args, pipes);
    // If we reach there we failed the execve.
    exit(1);
  }

  spawn_do_parent(ctx, process_out, pipes, child_pid);
}

// decode_u64 reads a big endian encoded 8 byte unsigned integer
static u_int64_t decode_u64(ctx_t *ctx, buf_t buf, u_int64_t offset, u_int64_t *out) {
  const size_t width = 8;
  char *len = buf_slice(ctx, buf, offset, width);
  if (ctx->is_error) {
    return 0;
  }
  for (size_t i = 0; i < width; i++) {
    *out = *out << (u_int64_t)8;
    // len is of length width
    *out = *out + (u_int64_t)(len[i]);
  }
  return offset + width;
}

// read_str reads a length prefixed str. In case of success the out buffer is a slice
// of the input buffer.
// We check that the last character of the string is equal to null, so it can be used as a C string
// without extra copying
static u_int64_t read_null_terminated_str(ctx_t *ctx, buf_t buf, u_int64_t offset, buf_t *out_str) {
  u_int64_t str_len = 0;
  offset = decode_u64(ctx, buf, offset, &str_len);
  if (ctx->is_error) {
    return 0;
  }
  char *data = buf_slice(ctx, buf, offset, str_len);
  if (ctx->is_error) {
    return 0;
  }
  offset += str_len;

  buf_t str_buf = {
      .data = data,
      .len = str_len,
  };
  if (str_len == 0) {
    ctx->is_error = 1;
    ctx->error = "tried to deserialize invalid string with length zero";
    return 0;
  }
  char last_byte = buf_get(ctx, str_buf, str_len - 1);
  if (ctx->is_error) {
    return 0;
  }
  if (last_byte != '\0') {
    ctx->is_error = 1;
    ctx->error = "tried to deserialize invalid string not null-terminated";
    return 0;
  }
  *out_str = str_buf;

  return offset;
}

// set_envs parses the output of the inject process and sets env variables from it.
//
// The ouput is encoded with the following format:
// <output> := <n number_of_env_items> <env_1>...<env_n>
// <env> := <env_name> <env_value>
// <env_name> := <string>
// <env_value> := <string>
// <string> := <n number_of_following_bytes> BYTE_1..BYTE_n-1 0x00
//
// <number_of_env_items> and <number_of_following_bytes> are 8 byte unsigned integer, big endian
// encoded
//
// Which gives us the following encoding for the example:
// [DD_SERVICE=test, DD_ENV=dev]
// <2> <11> DD_SERVICE 0x00 <5> test 0x00 <7> DD_ENV 0x00 <4> dev 0x00
//  ^ encoding 2 envs        ^ the value is 4 bytes + the null terminator
//      ^ the name is 10 bytes + the null terminator
//
// Encoder code in here:
// https://github.com/DataDog/auto_inject/blob/c3c06774eb0ad2340565983429cad2407ecc3f1e/preload_go/inject.go#L134-L154
//
// If the output is not correctly formatted, we will set the error flag and return.
//
// If a variable is found which requires re-exec to be performed, returns 1, otherwise returns 0
static int parse_and_set_envs(ctx_t *ctx, buf_t buf) {
  u_int64_t offset = 0;
  u_int64_t array_len = 0;
  int need_execv = 0;

  // Read the number of envs in the list
  offset = decode_u64(ctx, buf, offset, &array_len);
  if (ctx->is_error) {
    return 0;
  }

  for (u_int64_t i = 0; i < array_len; i++) {
    buf_t key_buf = {0};
    buf_t value_buf = {0};
    offset = read_null_terminated_str(ctx, buf, offset, &key_buf);
    if (ctx->is_error) {
      return 0;
    }
    offset = read_null_terminated_str(ctx, buf, offset, &value_buf);
    if (ctx->is_error) {
      return 0;
    }

    // This is valid because read_null_terminated_str ensures
    // that there is a null-terminator at the end of the key and value
    setenv(key_buf.data, value_buf.data, 1);
    if (strcmp(key_buf.data, "LD_PRELOAD") == 0) {
      // We need to re-exec to set the LD_PRELOAD value
      need_execv = 1;
    }
  }

  return need_execv;
}

static void execv_self(ctx_t *ctx, char *pid) {
  debug_println(ctx, "re-exec required");

  populate_args(ctx);
  if (ctx->is_error) {
    debug_println(ctx, "failed populating args");
    return;
  }
  debug_print_args(ctx);

  setenv(DD_FORCE_EXECV_ENVAR, pid, 1);

  char path[PATH_MAX];

  // Read the executable path
  ssize_t len = readlink(PROC_FS_EXE, path, sizeof(path) - 1);
  if (len == -1) {
    ctx_set_errno(ctx);
    debug_println(ctx, "could not read " PROC_FS_EXE);
    return;
  } else if (len == 0) {
    ctx->is_error = 1;
    ctx->error = "the path of the current executable is of length zero";
    return;
  }
  path[len] = '\0';

  // Run the rexec
  execv(path, ctx_args.argv);

  // If execv returns, there was an error
  ctx->is_error = 1;
  ctx->error = "returned from execv re-execution";
}

char *get_parent_id() {
  char *root_pid = getenv("DD_ROOT_PID");
  if (root_pid == NULL) {
    root_pid = (char *)"0";
  }

  pid_t parent_pid = getppid();
  char parent_pid_str[21];
  snprintf(parent_pid_str, sizeof(parent_pid_str), "%d", parent_pid);

  if (strcmp(parent_pid_str, root_pid) == 0) {
    return strdup("0");
  } else {
    return strdup(parent_pid_str);
  }
}

void set_offset(ctx_t *ctx) {
  struct timespec ts;
  if (clock_gettime(CLOCK_REALTIME, &ts) != 0) {
    debug_println(ctx, "failed to get current time");
    return;
  }
  uint64_t now = (uint64_t)ts.tv_sec * 1000000000LL + ts.tv_nsec;

  FILE *stat_file = fopen("/proc/self/stat", "r");
  if (stat_file == NULL) {
    debug_println(ctx, "failed to read proc/self/stat");
    return;
  }

  char buffer[4096];
  if (fgets(buffer, sizeof(buffer), stat_file) == NULL) {
    debug_println(ctx, "failed to read content of proc/self/stat");
    fclose(stat_file);
    return;
  }
  fclose(stat_file);

  char *stat_parts[64];
  int i = 0;
  char *token = strtok(buffer, " ");
  while (token != NULL && i < 64) {
    stat_parts[i++] = token;
    token = strtok(NULL, " ");
  }

  uint64_t start_time_ticks;
  if (sscanf(stat_parts[21], "%" PRIu64, &start_time_ticks) != 1) {
    debug_println(ctx, "failed to parse start time ticks");
    return;
  }

  uint64_t clk_tck = (uint64_t)sysconf(_SC_CLK_TCK);
  uint64_t offset = now - (start_time_ticks * 1000000000LL) / clk_tck;

  char offset_str[32];
  snprintf(offset_str, sizeof(offset_str), "%" PRIu64, offset);
  setenv("DD_OFFSET", offset_str, 1);

  char clk_tck_str[32];
  snprintf(clk_tck_str, sizeof(clk_tck_str), "%" PRIu64, clk_tck);
  setenv("DD_SC_CLK_TCK", clk_tck_str, 1);
}

uint64_t hash_djb2(unsigned char *s) {
  uint64_t hash = 5381; /* init value */
  size_t i = 0;
  while (s[i] != '\0') {
    hash = ((hash << 5) + hash) + s[i];
    i++;
  }
  return hash;
}

void setup_trace_envs(ctx_t *ctx) {
  if (!is_trace_enabled()) {
    debug_println(ctx, "not setting up trace envs");
    return;
  }

  if (getenv("DD_TRACE_ID") == NULL) {
    char hostname[256];
    if (gethostname(hostname, sizeof(hostname)) != 0) {
      debug_println(ctx, "failed to get hostname");
      return;
    }
    time_t t = time(NULL);
    char combined[512];
    snprintf(combined, sizeof(combined), "%s%ld", hostname, t);
    uint64_t seed = hash_djb2((unsigned char *)combined);
    srandom((unsigned int)seed);
    uint64_t trace_id = (uint64_t)random() << 32 | random();

    char trace_id_str[21];
    snprintf(trace_id_str, sizeof(trace_id_str), "%" PRIu64, trace_id);
    setenv("DD_TRACE_ID", trace_id_str, 1);
    debug_println(ctx, "setting_trace_id %s", trace_id_str);
  }

  if (getenv("DD_ROOT_PID") == NULL) {
    char *parent_pid = get_parent_id();
    setenv("DD_ROOT_PID", parent_pid, 1);
    debug_println(ctx, "setting_root_pid %s", parent_pid);

    set_offset(ctx);
  }
}

#define INJECT_TRACE_CMD "trace"

static void __attribute__((destructor)) close_datadog(void) {
  ctx_t ctx = {
      .is_debug = is_debug(),
      .is_error = 0,
      .error = NULL,
  };

  if (!is_trace_enabled()) {
    debug_println(&ctx, "process closing and trace disabled");
    return;
  }

  char processing_out_buf[PROCESSING_OUT_BUF_SIZE] = {0};
  buf_t processing_out = {
      .data = processing_out_buf,
      .len = PROCESSING_OUT_BUF_SIZE,
  };
  char *parent_id = get_parent_id();
  setenv("DD_PARENT_PID", parent_id, 1);

  spawn_with_stdout(&ctx, &processing_out, (char *)INJECT_TRACE_CMD);
  if (ctx.is_error) {
    debug_println(&ctx, "error while running inject trace");
    debug_println(&ctx, "%s", ctx.error ? ctx.error : "error is missing");
  }
}

__attribute__((visibility("default"))) void _exit(int status) {
  close_datadog();
  syscall(SYS_exit_group, status);
  // copied from https://git.musl-libc.org/cgit/musl/tree/src/exit/_Exit.c to avoid a warning
  // because the function is marked as noreturn
  for (;;) {
    syscall(SYS_exit, status);
  }
}

static void __attribute__((constructor)) init_datadog(void) {
  ctx_t ctx = {
      .is_debug = is_debug(),
      .is_error = 0,
      .error = NULL,
  };

  BACKUP_ENVIRON(environ, environ_bkp);

  ctx.is_debug = is_debug();
  debug_println(&ctx, "debug flag set, running injection");

  if (!is_enabled()) {
    debug_println(&ctx, "disabled flag set, not injecting");
    return;
  }

  // If we have to re-execute with execv, then we set this variable
  // to the pid of the current process. Check here to avoid recursion
  char pid[8];
  sprintf(pid, "%d", getpid());
  const char *force_exec_env = getenv(DD_FORCE_EXECV_ENVAR);

  if (force_exec_env != NULL && strcmp(force_exec_env, pid) == 0) {
    debug_println(&ctx, "re-execution of library, not re-injecting");
    unsetenv(DD_FORCE_EXECV_ENVAR);
    return;
  }
  setup_trace_envs(&ctx);

  char processing_out_buf[PROCESSING_OUT_BUF_SIZE] = {0};
  buf_t processing_out = {
      .data = processing_out_buf,
      .len = PROCESSING_OUT_BUF_SIZE,
  };

  spawn_with_stdout(&ctx, &processing_out, (char *)INJECT_PROCESS_CMD);
  if (ctx.is_error) {
    debug_println(&ctx, "error while running inject process");
    debug_println(&ctx, "%s", ctx.error ? ctx.error : "error is missing");
    return;
  }

  int need_execv = parse_and_set_envs(&ctx, processing_out);

  if (ctx.is_error) {
    debug_println(&ctx, "error while setting envs");
    debug_println(&ctx, "%s", ctx.error ? ctx.error : "error is missing");
    return;
  }

  if (need_execv == 1) {
    if (is_environ_original_envp()) {
      execv_self(&ctx, pid);
      if (ctx.is_error) {
        debug_println(&ctx, "error while re-executing with execv");
        debug_println(&ctx, "%s", ctx.error ? ctx.error : "error is missing");
        return;
      }
    } else {
      debug_println(&ctx, "we couldn't get the original envp pointer, skip re-exec");
    }
  }
}
