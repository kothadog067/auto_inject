#include "preload.h"

int dd_preload_array_len(char *const *array) {
  int dd_preload_array_len = 0;
  for (int i = 0; array[i] != NULL; i++) {
    dd_preload_array_len++;
  }
  return dd_preload_array_len;
}

const char *dd_preload_cut_prefix(const char *prefix, const char *str) {
  size_t prefix_idx = 0, str_idx = 0;
  while (prefix[prefix_idx] != 0 && str[str_idx] != 0) {
    if (prefix[prefix_idx] != str[str_idx]) {
      return NULL;
    }
  }
  if (prefix[prefix_idx] == 0) {
    return &str[str_idx];
  }
  return NULL;
}

bool dd_preload_is_falsy(const char *str) {
  return strcmp("N", str) == 0 || strcmp("n", str) == 0 ||
         strcmp("FALSE", str) == 0 || strcmp("false", str) == 0 ||
         strcmp("0", str) == 0;
}

bool dd_preload_read_env(dd_preload_exec_context *ctx) {
  char *const *cur_env = ctx->envp;
  bool instrumentation_enabled = true;
  while (cur_env != NULL) {
    const char *debug_flag =
        dd_preload_cut_prefix(DD_APM_INSTRUMENTATION_DEBUG_ENV, *cur_env);
    if (debug_flag != NULL) {
      ctx->debug = !dd_preload_is_falsy(debug_flag);
    }

    const char *instrumentation_enabled_flag =
        dd_preload_cut_prefix(DD_INSTRUMENT_SERVICE_WITH_APM_ENV, *cur_env);
    if (instrumentation_enabled_flag != NULL) {
      if (dd_preload_is_falsy(debug_flag)) {
        return false;
      }
    }
    ++cur_env;
  }
  return instrumentation_enabled;
}

void dd_preload_spaw_child(dd_preload_exec_context ctx, const char *path,
                           char *const argv[], char *const envp[],
                           int stdout_pipes[2]) {
  int res;
  int pipe_reader = stdout_pipes[0], pipe_writer = stdout_pipes[1];

  res = close(pipe_reader);
  if (res < 0) {
    DD_DEBUG(ctx, "failed to close the pipe_reader res=%i err=%s\n", res,
             strerror(errno))
    return;
  }
  res = dup2(pipe_writer, STDOUT_FILENO);
  if (res < 0) {
    DD_DEBUG(ctx, "failed to setup pipe as stdin res=%i err=%s\n", res,
             strerror(errno))
    return;
  }

  res = old_execve(path, argv, envp);
  DD_DEBUG(ctx, "old_execve failed res=%i err=%s\n", res, strerror(errno))
  return;
}

pid_t dd_preload_spawn_command(dd_preload_exec_context ctx, const char *path,
                               char *const *argv, char *const *envp,
                               int *out_stdout_pipe) {
  int pipes[2];
  int res;
  res = pipe(pipes);
  if (res < 0) {
    DD_DEBUG(ctx, "failed to create pipe for stdout res=%i\n", res)
    return res;
  }
  int pipe_reader = pipes[0], pipe_writer = pipes[1];

  pid_t pid = fork();
  if (pid != 0) {
    // We are still in the parent process

    res = close(pipe_writer);
    if (res < 0) {
      DD_DEBUG(ctx, "failed to close the pipe writer res=%i err=%s\n", res,
               strerror(errno))
    }
    *out_stdout_pipe = pipe_reader;
    return pid;
  }
  dd_preload_spaw_child(ctx, path, argv, envp, pipes);
  // if we reach here, the exec somehow failed
  exit(1);
}

char *const *dd_preload_inject_process_argv(dd_preload_exec_context ctx) {
  const int extra_argv = 1;

  size_t og_argv_len = dd_preload_array_len(ctx.argv);

  const char **inject_process_argv =
      calloc(og_argv_len + extra_argv, sizeof(char *));

  // One extra argv
  inject_process_argv[0] = PROCESS_BINARY_PATH;

  for (size_t i = 0; i < og_argv_len; i++) {
    inject_process_argv[i + extra_argv] = ctx.argv[i];
  }

  return (char *const *)(void *)inject_process_argv;
}

int old_execve(const char *path, char *const argv[], char *const envp[]) {
  /* do we need to use environ if envp is null? */
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wdeprecated-declarations"
  return syscall(SYS_execve, path, argv, envp);
#pragma GCC diagnostic pop
}

int dd_preload_set_read_pipe_non_block(int read_pipe) {
  return fcntl(read_pipe, F_SETFL, O_RDONLY | O_NONBLOCK);
}

static bool fd_reader(cmp_ctx_t *ctx, char *data, size_t limit) {
  size_t bytes_read = (size_t)read(*(int *)(ctx->buf), data, limit);
  return bytes_read < limit;
}

int dd_preload_read_inject_process_out(int read_pipe,
                                       dd_preload_process_res *out_res) {
  cmp_ctx_t cmp_ctx = {0};
  cmp_init(&cmp_ctx, &read_pipe, (cmp_reader)fd_reader, NULL, NULL);

  char *filename = NULL;
  char **args = NULL, **env = NULL;

  uint32_t map_size = 0;
  if (!cmp_read_map(&cmp_ctx, &map_size)) {
    goto error;
  }
  for (uint32_t i = 0; i < map_size; i++) {
    char key[64] = {0};
    uint32_t key_size = sizeof(key) - 1;
    // Read at most 63 bytes
    if (cmp_read_str(&cmp_ctx, key, &key_size)) {
      goto error;
    }

    if (strcmp(key, "fileName") == 0 && filename == NULL) {
      if (!dd_preload_cmp_read_messagepack_bin(&cmp_ctx, &filename)) {
        goto error;
      }
    } else if (strcmp(key, "args") == 0 && args == NULL) {
      if (!dd_preload_cmp_read_messagepack_bin_array(&cmp_ctx, &args)) {
        goto error;
      }
    } else if (strcmp(key, "env") == 0 && env == NULL) {
      if (!dd_preload_cmp_read_messagepack_bin_array(&cmp_ctx, &args)) {
        goto error;
      }
    } else {
      goto error;
    }
  }
  if (filename == NULL || args == NULL || env == NULL) {
    goto error;
  }
  out_res->path = filename;
  out_res->argv = args;
  out_res->envp = env;

  return 0;

error:
  free(filename);
  dd_preload_free_nil_terminated_array(args);
  dd_preload_free_nil_terminated_array(env);
  return -1;
}

// * array either null, or a null terminated array
void dd_preload_free_nil_terminated_array(char **array) {
  if (array == NULL) {
    return;
  }
  for (int i = 0; array[i] != NULL; i++) {
    free(array[i]);
  }
  free(array);
}

bool dd_preload_cmp_read_messagepack_bin_array(cmp_ctx_t *cmp_ctx,
                                               char ***array) {
  uint32_t array_size;
  if (!cmp_read_array(cmp_ctx, &array_size)) {
    return -1;
  }
  *array = calloc(array_size + 1, sizeof(char *));
  for (uint32_t i = 0; i < array_size; i++) {
    if (!dd_preload_cmp_read_messagepack_bin(cmp_ctx, &(*array)[i])) {
      return false;
    }
  }
  return true;
}

bool dd_preload_cmp_read_messagepack_bin(cmp_ctx_t *cmp_ctx, char **str) {
  uint32_t str_size;
  if (!cmp_read_bin_size(cmp_ctx, &str_size)) {
    return false;
  }
  // Allow 1 more for the null-terminator. The str is zeroed so no need to
  // explicitely set it
  *str = calloc(str_size + 1, sizeof(char));
  if (!fd_reader(cmp_ctx, *str, str_size)) {
    return false;
  }
  return true;
}

int execve(const char *path, char *const argv[], char *const envp[]) {
  int res;
  dd_preload_exec_context ctx = {
      .path = path,
      .argv = argv,
      .envp = envp,
      .debug = false,
  };
  bool instrumentation_enabled = dd_preload_read_env(&ctx);
  if (!instrumentation_enabled) {
    old_execve(path, argv, envp);
  }

  char *const *inject_process_argv = dd_preload_inject_process_argv(ctx);
  int inject_process_stdout = -1;
  pid_t inject_process_pid =
      dd_preload_spawn_command(ctx, PROCESS_BINARY_PATH, inject_process_argv,
                               ctx.envp, &inject_process_stdout);
  if (inject_process_pid < 0) {
    // todo handle error
  }
  res = waitpid(inject_process_pid, NULL, 0);
  if (res < 0) {
    // todo handle error
  }

  return old_execve(path, argv, envp);
}

int dd_preload_read_buffer_until_eof(int fd, char **out_buf) {
  const size_t initial_buf_size = 4096;
  size_t buf_len = 0, buf_capacity = initial_buf_size;

  *out_buf = malloc(buf_capacity * sizeof(char));

  while (true) {
    int available = buf_capacity - buf_len;
    int bytes_read = read(fd, *out_buf, available);
    if (bytes_read < 0) {
      // todo handle errors
      return bytes_read;
    }
    if (bytes_read == 0) {
      // Reached EOF
      return buf_len;
    }
    buf_len = buf_len + bytes_read;
    if (buf_len == buf_capacity) {
      int new_capacity = buf_capacity * 2;
      *out_buf = realloc(*out_buf, new_capacity);
      buf_capacity = new_capacity;
    }
  }
}

struct alarm_ctx {
  struct sigaction old_sigaction;
  struct itimerval old_itimerval;
} typedef alarm_ctx_t;

int dd_preload_setup_alarm(alarm_ctx_t *alarm_ctx, int timeout_ms) {
  int res = 0;
  struct sigaction new_action = {0};
  sigemptyset(&new_action.sa_mask);

  res = sigaction(SIGALRM, &new_action, &alarm_ctx->old_sigaction);
  if (res < 0) {
    return res;
  }
  struct itimerval itimerval = {0};
  itimerval.it_value.tv_sec = timeout_ms / 1000;
  itimerval.it_value.tv_usec = (timeout_ms % 1000) * 1000;

  return setitimer(ITIMER_REAL, &itimerval, &alarm_ctx->old_itimerval);
}

int dd_preload_disarm_alarm(alarm_ctx_t *alarm_ctx) {
  int res = 0;


  // Restore previous signal handler
  res = sigaction(SIGALRM, &alarm_ctx->old_sigaction, NULL);
  if (res < 0) {
    return res;
  }
  return 0;
}

int dd_preload_wait_process_output(dd_preload_exec_context ctx, pid_t pid,
                                   int pipe_reader, int timeout_ms,
                                   char **out_buf) {
  int res;
  alarm_ctx_t alarm_ctx = {0};
  

  char *buf = NULL;
  res = dd_preload_read_buffer_until_eof(pipe_reader, &buf);
  if (res < 0) {
  }
}
