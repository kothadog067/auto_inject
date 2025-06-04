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
#include <limits.h>
#include <signal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/time.h>
#include <sys/types.h>
#include <sys/wait.h>
#include <unistd.h>

#include <dd/configuration.h>
#include <dd/glibc_compat.h>
#include <dd/inject.h>
#include <dd/log.h>
#include <dd/memfd.h>
#include <dd/metadata.h>
#include <dd/platform.h>
#include <dd/proc_pid_maps.h>
#include <dd/process.h>
#include <dd/runtime_id.h>
#include <dd/sigsetjmp.h>
#include <dd/telemetry.h>

#include "lang/dotnet/dotnet.h"
#include "lang/jvm/jvm.h"
#include "lang/nodejs/nodejs.h"
#include "lang/php/php.h"
#include "lang/python/python.h"
#include "lang/ruby/ruby.h"

// 64KiB
#define PROCESSING_OUT_BUF_SIZE 65536

#define PROCESS_CMD_TIMEOUT_EXIT_CODE_OUTPUT_WRITTEN 52
#define PROCESS_CMD_TIMEOUT_EXIT_CODE_OUTPUT_NOT_WRITTEN 53
#define PROCESS_CMD_TIMEOUT_EXIT_CODE_INVALID_ARGS 54
#define PROCESS_CMD_TIMEOUT_EXIT_CODE_INJECTION_ERROR 55

// 8Mib
#define MAX_ENVP_STACK_DIFFERENCE 8388608

#define DD_FORCE_EXECV_ENVAR "DD_INTERNAL_FORCE_EXECV"
#define PROC_FS_EXE "/proc/self/exe"
char main_exec_path[PATH_MAX];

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

void populate_main_exec_path(ctx_t *ctx) {
  // Read the executable path
  ssize_t len = readlink(PROC_FS_EXE, main_exec_path, sizeof(main_exec_path) - 1);
  if (len == -1) {
    ctx_set_errno(ctx);
    // TODO: implement a solution that does not rely solely on procfs (as it might be
    // inaccessible/absent)
    DD_LOG_ERROR("could not read " PROC_FS_EXE);
    return;
  } else if (len == 0) {
    ctx_set_error(ctx, "the path of the current executable is of length zero");
    return;
  }
  main_exec_path[len] = '\0';
}

static void debug_print_args(args_t *args) {
  for (int i = 0; i < args->argc; i++) {
    DD_LOG_DEBUG("argv[%d]: '%s'\n", i, args->argv[i]);
  }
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
  if (config_log_level() < LOG_DEBUG || !(config_log_sinks() & LOG_SINK_STDERR)) {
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
    ctx_set_error(ctx, "out of bound buffer access");
    return 0;
  }
  return buf.data[idx];
}

static char *buf_slice(ctx_t *ctx, buf_t buf, size_t idx, size_t slice_len) {
  if (idx + slice_len > buf.len) {
    ctx_set_error(ctx, "out of bound buffer slice");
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
    buf_len += (size_t)bytes_read;  // safe cast, bytes_read > 0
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
  DD_LOG_ERROR(
      "executing the inject process failed:%s", ctx->error ? ctx->error : "error is missing"
  );
}

static void spawn_do_parent(ctx_t *ctx, buf_t *process_out, int pipes[2], pid_t child_pid) {
  int res = 0;
  // pipes length is 2
  int pipe_reader = pipes[0], pipe_writer = pipes[1];
  res = close(pipe_writer);
  if (res < 0) {
    ctx_set_errno(ctx);
    TELEMETRY_INCR(ctx, "inject.error", "reason:process_close_pipe_writer");
    close(pipe_reader);
    return;
  }

  read_to_end(pipe_reader, process_out);
  DD_LOG_DEBUG("done waiting!");

  res = close(pipe_reader);
  if (res < 0) {
    ctx_set_error(ctx, "failed to close read end of the pipe");
    TELEMETRY_INCR(ctx, "inject.error", "reason:process_close_pipe_reader");
    return;
  }

  int fork_status = 0;
  res = waitpid(child_pid, &fork_status, 0);
  if (res < 0) {
    ctx_set_error(ctx, "failed to wait on inject process");
    TELEMETRY_INCR(ctx, "inject.error", "reason:process_wait");
    return;
  }
  if (WIFEXITED(fork_status)) {
    int exit_status = WEXITSTATUS(fork_status);
    if (exit_status != 0) {
      DD_LOG_WARNING("inject process exited with error %d", exit_status);
      switch (exit_status) {
        // We don't want to set the error flag if the error code is the one used by the timeout.
        //
        // This case is going to happen most of the time because the inject process timed out
        // But since the only and last blocking operation is sending telmetry, we will have received
        // injection commands properly, before hitting the timeout.
        // So we just log the error without bubbling it up, and will try to parse the output of the
        // inject process.
        case PROCESS_CMD_TIMEOUT_EXIT_CODE_OUTPUT_WRITTEN:
          DD_LOG_DEBUG("inject process timeout, but output was written");
          break;

        case PROCESS_CMD_TIMEOUT_EXIT_CODE_OUTPUT_NOT_WRITTEN:
          ctx_set_error(ctx, "inject process timeout");
          TELEMETRY_INCR(ctx, "inject.error", "reason:process_inject_process_timeout");
          break;

        case PROCESS_CMD_TIMEOUT_EXIT_CODE_INVALID_ARGS:
          ctx_set_error(ctx, "inject process error: invalid arguments");
          TELEMETRY_INCR(ctx, "inject.error", "reason:process_inject_invalid_args");
          break;

        // We don't send telemetry for this exit code, because it should have already been sent
        // in the inject process.
        case PROCESS_CMD_TIMEOUT_EXIT_CODE_INJECTION_ERROR:
          ctx_set_error(ctx, "inject process error: injection error");
          break;

        // This should not happen, so we send telemetry
        default:
          ctx_set_error(ctx, "inject process error: unknown exit code");
          TELEMETRY_TAG(tag_reason, "reason:process_exit_%d", exit_status);
          TELEMETRY_INCR(ctx, "inject.error", tag_reason);
          break;
      }
      return;
    }
    DD_LOG_DEBUG("go process exit status: %d", exit_status);
  } else if (WIFSIGNALED(fork_status)) {
    DD_LOG_ERROR("inject process killed by signal %d", WTERMSIG(fork_status));
    ctx_set_error(ctx, "inject process killed by signal");

    TELEMETRY_TAG(tag_reason, "reason:process_signal_%d", WTERMSIG(fork_status));
    TELEMETRY_INCR(ctx, "inject.error", tag_reason);
    return;
  }
}

#ifndef INSTALL_PATH
#error "INSTALL_PATH is not set."
#endif

#ifndef INJECT_VERSION
#error "INJECT_VERSION is not set."
#endif

#define PROCESS_PATH INSTALL_PATH "/inject/process"
#define INJECT_PROCESS_CMD "inject"

static inline void print_cmdline(size_t argc, char **argv) {
  DD_LOG_DEBUG("executing: '");
  for (size_t i = 0; i < argc; i++) {
    if (argv[i]) {
      DD_LOG_DEBUG("%s ", argv[i]);
    }
  }
}

#define VERSION_STRING_PATTERN "MMM.bbb.ppp"

static void spawn_with_stdout(ctx_t *ctx, buf_t *process_out) {
  char *path = (char *)PROCESS_PATH;
  const char *language = "";  // Static language string
  char version[sizeof(VERSION_STRING_PATTERN)] = {0};
  int res;

  for (size_t ix = 0; ix < ARRAY_LENGTH(languages); ix++) {
    if (!languages[ix]->is_match()) {
      continue;
    }

    DD_LOG_DEBUG("Detected languge: %s", languages[ix]->codename);
    language = languages[ix]->codename;
    if (write_data_to_memfd(MEMFD_LANGUAGE_DETECT_FILENAME, language) < 0) {
      DD_LOG_WARNING("failed to write language to memfd");
    } else {
      DD_LOG_DEBUG("wrote language to memfd file");
    }
    if (languages[ix]->get_version_string((char *)&version, sizeof(version))) {
      DD_LOG_DEBUG("%s version: %s", languages[ix]->codename, version);
      break;
    }
  }

  char *args[] = {
      path,
      (char *)INJECT_PROCESS_CMD,
      (char *)platform_libc_version(),
      (char *)language,
      (char *)version,
      (char *)get_runtime_id(),
      NULL,
  };

  res = 0;
  int pipes[2] = {0};
  res = pipe(pipes);
  if (res < 0) {
    ctx_set_errno(ctx);
    TELEMETRY_INCR(ctx, "inject.error", "reason:proces_pipe_creation_failed");
    return;
  }

  print_cmdline(ARRAY_LENGTH(args), args);

  pid_t child_pid = fork();
  if (child_pid < 0) {
    ctx_set_errno(ctx);
    TELEMETRY_INCR(ctx, "inject.error", "reason:process_fork_failed");
    return;
  }
  if (child_pid == 0) {
    // We are the child
    spawn_do_child(ctx, path, args, pipes);
    // If we reach there we failed the execve.
    // TODO: We assume exit code 127 (command not found) as the most likely reason,
    // but we should verify the execve result.
    exit(127);
  }
  DD_LOG_DEBUG("spawned the go process with pid: %d", child_pid);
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
    ctx_set_error(ctx, "tried to deserialize invalid string with length zero");
    return 0;
  }
  char last_byte = buf_get(ctx, str_buf, str_len - 1);
  if (ctx->is_error) {
    return 0;
  }
  if (last_byte != '\0') {
    ctx_set_error(ctx, "tried to deserialize invalid string not null-terminated");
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
    TELEMETRY_INCR(ctx, "inject.error", "reason:parse_envs_decode_u64");
    return 0;
  }

  for (u_int64_t i = 0; i < array_len; i++) {
    buf_t key_buf = {0};
    buf_t value_buf = {0};
    offset = read_null_terminated_str(ctx, buf, offset, &key_buf);
    if (ctx->is_error) {
      TELEMETRY_INCR(ctx, "inject.error", "reason:parse_envs_read_key");
      return 0;
    }
    offset = read_null_terminated_str(ctx, buf, offset, &value_buf);
    if (ctx->is_error) {
      TELEMETRY_INCR(ctx, "inject.error", "reason:parse_envs_read_value");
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
  DD_LOG_DEBUG("re-exec required");

  args_t args;
  process_get_args(ctx, &args);
  if (ctx->is_error) {
    DD_LOG_WARNING("failed to identify process args");
    TELEMETRY_INCR(ctx, "inject.error", "reason:failed_to_find_argv");
    return;
  }
  debug_print_args(&args);
  setenv(DD_FORCE_EXECV_ENVAR, pid, 1);

  // Run the rexec
  execv(main_exec_path, args.argv);

  // If execv returns, there was an error
  ctx_set_error(ctx, "returned from execv re-execution");
  TELEMETRY_INCR(ctx, "inject.error", "reason:execv_self_execv");
}

static int injection_safe() {
  if (strstr(main_exec_path, "/ksh9")) {
    DD_LOG_WARNING("unsafe executable detected: ksh");
    return 0;
  }

  return 1;
}

static void __attribute__((constructor)) init_datadog(void) {
  ctx_t main_ctx = {.is_error = 0, .error = NULL};
  ctx_t *ctx = &main_ctx;

  runtime_id_init();
  config_init();
  log_init();
  platform_init();
  populate_main_exec_path(ctx);
  DD_LOG_DEBUG("injector version: '%s'", INJECT_VERSION);
  DD_LOG_DEBUG("GO Process path: '%s'", PROCESS_PATH);
  DD_LOG_DEBUG("Main executable path: '%s'", main_exec_path);
  DD_LOG_DEBUG("debug flag set, running injection");

  if (!config_is_enabled()) {
    DD_LOG_DEBUG("disabled flag set, not injecting");
    return;
  }

  if (!injection_safe()) {
    DD_LOG_ERROR("injection is unsafe, aborting");
    return;
  }

  init_process(ctx);
  if (ctx->is_error) {
    DD_LOG_ERROR(
        "failed to initialize process module: %s", ctx->error ? ctx->error : "error is missing"
    );
    goto cleanup;
  }

  record_metadata();

  // If we have to re-execute with execv, then we set this variable
  // to the pid of the current process. Check here to avoid recursion
  char pid[8];
  sprintf(pid, "%d", getpid());
  const char *force_exec_env = getenv(DD_FORCE_EXECV_ENVAR);

  if (force_exec_env != NULL && strcmp(force_exec_env, pid) == 0) {
    DD_LOG_DEBUG("re-execution of library, not re-injecting");
    unsetenv(DD_FORCE_EXECV_ENVAR);
    return;
  }

  char processing_out_buf[PROCESSING_OUT_BUF_SIZE] = {0};
  buf_t processing_out = {
      .data = processing_out_buf,
      .len = PROCESSING_OUT_BUF_SIZE,
  };

  spawn_with_stdout(ctx, &processing_out);
  if (ctx->is_error) {
    DD_LOG_ERROR(
        "error while running inject process: %s", ctx->error ? ctx->error : "error is missing"
    );
    goto cleanup;
  }

  int need_execv = parse_and_set_envs(ctx, processing_out);
  if (ctx->is_error) {
    DD_LOG_ERROR("error while setting envs: %s", ctx->error ? ctx->error : "error is missing");
    goto cleanup;
  }

  if (need_execv == 1) {
    if (is_environ_original_envp()) {
      execv_self(ctx, pid);
      if (ctx->is_error) {
        DD_LOG_ERROR(
            "error while re-executing with execv: %s", ctx->error ? ctx->error : "error is missing"
        );

        TELEMETRY_INCR(ctx, "inject.error", "reason:reexec");
        goto cleanup;
      }
    } else {
      DD_LOG_ERROR("we couldn't get the original envp pointer, skip re-exec");
      TELEMETRY_INCR(ctx, "inject.error", "reason:reexec_failed_original_envp_pointer");
    }
  }

  // Cleanup cannot be done in a lib destructor because it's not always called
cleanup:
  telemetry_client_release();
}
