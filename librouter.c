#define _GNU_SOURCE
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <dlfcn.h>
#include <sys/types.h>
#include <sys/time.h>
#include <unistd.h>
#include <fcntl.h>
#include <signal.h>
#include <errno.h>

/*
 # Datadog LD_PRELOAD hook:

 This code will potentially be loaded and run in all processes of hundred thousand hosts, so
 we need to be extra carreful to not introduce or vulnerability or bugs.
 To ensure safety we need to enforce a few rules:

 ## Symbol visibility:
 Since we use LD_PRELOAD, any visible symbol will overwrite similarly named symbols in
 customer applications.
 * All functions defined should be prefixed by dd_preload_
 * All functions defined  should be marked as static

 ## Memory safety:
 C arrays are dangerous because of out-of-bound accesses.
 * We should restrict the use of zero-terminated char* as much as possible
 * All arrays passed as parameters or returned should have an extra size_t length parameter attached
 * All indexing should either:
   * Have a check for the array length associated
   * Have a comment explaining why this is valid

 ## Error handling:
 Obviously, not handling errors correctlt causes logic bugs and unexpected behaviours.
 * All functions producing errors that need to be hanlded should take a
    dd_preload_ctx_t *ctx as first parameter
 * After all functions dd_preload_ctx_t *ctx, the error flag should be checked

*/

// 64KiB
#define PROCESSING_OUT_BUF_SIZE 65536

// Max length of a env key or value, _without the null-terminator_
// 8KiB - 1
#define ENV_MAX_SIZE 8191

typedef struct dd_preload_ctx_t
{
    // debug flag
    int is_debug;
    // error flag, not zero if we encountered an error
    int is_error;
    // A static string describing the error. It
    const char *error;
} dd_preload_ctx_t;

void dd_preload_ctx_set_errno(dd_preload_ctx_t *ctx)
{
    ctx->is_error = 1;
    ctx->error = strerror(errno);
}

// str should be zero terminated
static int dd_preload_is_falsy(const char *str)
{
    return strcmp(str, "false") == 0 || strcmp(str, "FALSE") == 0 || strcmp(str, "0") == 0 || strcmp(str, "n") == 0 || strcmp(str, "N") == 0;
}

static int dd_preload_is_debug(void)
{
    const char *debug_env = getenv("DD_APM_INSTRUMENTATION_DEBUG");
    return debug_env != NULL && !dd_preload_is_falsy(debug_env);
}

static int dd_preload_is_enabled(void)
{
    const char *enabled_env = getenv("DD_INSTRUMENT_SERVICE_WITH_APM");
    return enabled_env == NULL || !dd_preload_is_falsy(enabled_env);
}

// dd_preload_debug_println will print the message and append a line jump at the end
// char is nullable, zero terminated
static void dd_preload_debug_println(dd_preload_ctx_t *ctx, const char *message)
{
    if (ctx->is_debug && message != NULL)
    {
        fprintf(stderr, "[datadog_preload_hook] %s\n", message);
    }
}

static void dd_preload_alarm_handler(int sig)
{
    (void)(sig);
}

typedef struct dd_preload_alarm
{
    struct sigaction old_sigaction;
    struct itimerval old_itimerval;
} dd_preload_alarm_t;

static void dd_preload_setup_alarm(dd_preload_ctx_t *ctx, dd_preload_alarm_t *alarm, int timeout_ms)
{
    int res = 0;
    struct sigaction new_action = {0};
    new_action.sa_handler = dd_preload_alarm_handler;
    sigemptyset(&new_action.sa_mask);

    res = sigaction(SIGALRM, &new_action, &alarm->old_sigaction);
    if (res < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        return;
    }
    struct itimerval itimerval = {0};
    itimerval.it_value.tv_sec = timeout_ms / 1000;
    itimerval.it_value.tv_usec = (timeout_ms % 1000) * 1000;

    res = setitimer(ITIMER_REAL, &itimerval, &alarm->old_itimerval);
    if (res < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        return;
    }
}

static void dd_preload_disarm_alarm(dd_preload_ctx_t *ctx, dd_preload_alarm_t *alarm)
{
    int res = 0;
    // Restore previous timer
    res = setitimer(ITIMER_REAL, &alarm->old_itimerval, NULL);
    if (res < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        return;
    }
    // Restore previous signal handler
    res = sigaction(SIGALRM, &alarm->old_sigaction, NULL);
    if (res < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        return;
    }
}

static void dd_preload_execve_process(dd_preload_ctx_t *ctx, char *file, char **args, char **envs, int stdout_pipes[2])
{
    int res = 0;

    // stdout_pipes is of length 2
    int pipe_reader = stdout_pipes[0], pipe_writer = stdout_pipes[1];
    res = close(pipe_reader);
    if (res < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        return;
    }

    res = dup2(pipe_writer, STDOUT_FILENO);
    if (res < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        return;
    }

    // If we are not in debug mode, blackhole the inject process stderr
    if (!ctx->is_debug)
    {
        int devnull_fd = open("/dev/null", O_RDONLY);
        if (devnull_fd < 0)
        {
            dd_preload_ctx_set_errno(ctx);
            return;
        }
        res = dup2(devnull_fd, STDERR_FILENO);
        if (res < 0)
        {
            dd_preload_ctx_set_errno(ctx);
            return;
        }
    }

    res = execve(file, args, envs);
    if (res < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        return;
    }
}

// dd_preload_buf_t contains a char* which is valid over the associated length
// The data can be either owned, in which case i needs to be free-d after use
// or a slice of another buffer.
typedef struct dd_preload_buf_t
{
    char *data;
    size_t len;
} dd_preload_buf_t;

static char dd_preload_get(dd_preload_ctx_t *ctx, dd_preload_buf_t buf, size_t idx)
{
    if (idx >= buf.len)
    {
        ctx->is_error = 1;
        ctx->error = "out of bound buffer access";
        return 0;
    }
    return buf.data[idx];
}

static char *dd_preload_slice(dd_preload_ctx_t *ctx, dd_preload_buf_t buf, size_t idx, size_t slice_len)
{
    if (idx + slice_len > buf.len)
    {
        ctx->is_error = 1;
        ctx->error = "out of bound buffer slice";
        return NULL;
    }
    return &buf.data[idx];
}

// dd_preload_buf_to_str allocates a new char* with one extra character for the null
// terminator and copy the buffer to this newly allocated string, with the null terminator
// static char *dd_preload_buf_to_str(dd_preload_buf_t buf)
// {
//     char *str = malloc(buf.len + 1);
//     memcpy(str, buf.data, buf.len);
//     str[buf.len] = 0;
//     return str;
// }

// dd_preload_read_to_end reads from the buffer and returns a variable size buffer.
// It reads until it reaches EOF, or the first error and returns what it has read until then.
// The buffer capacity is doubled everytime length reaches capacity.
//
// In particular, it is interrupted by EINTR, and never returns an error
static void dd_preload_read_to_end(int reader_fd, dd_preload_buf_t *process_out)
{
    size_t buf_capacity = process_out->len, buf_len = 0;
    char *buf = process_out->data;

    while (1)
    {
        // No underflow, len is always less than cap
        size_t leftover_capacity = buf_capacity - buf_len;

        ssize_t bytes_read = read(reader_fd, &buf[buf_len], leftover_capacity);
        if (bytes_read <= 0)
        {
            // Either we received an error while reading or we hit EOF
            break;
        }
        buf_len += bytes_read;
        if (buf_capacity == buf_len)
        {
            // We have reached max capacity
            break;
        }
    }
    // Set the buffer len to be the amount of data we read
    process_out->len = buf_len;
    return;
}

static void dd_preload_spawn_do_child(dd_preload_ctx_t *ctx, char *file, char **args, char **envs, int pipes[2])
{
    dd_preload_execve_process(ctx, file, args, envs, pipes);
    dd_preload_debug_println(ctx, "executing the inject process failed");
    if (ctx->is_error)
    {
        dd_preload_debug_println(ctx, "error: ");
        dd_preload_debug_println(ctx, ctx->error);
    }
    else
    {
        dd_preload_debug_println(ctx, "no error flag set ???");
    }
}

static void dd_preload_spawn_do_parent(dd_preload_ctx_t *ctx, dd_preload_buf_t *process_out, int pipes[2], pid_t child_pid)
{
    int res = 0;
    // pipes length is 2
    int pipe_reader = pipes[0], pipe_writer = pipes[1];
    res = close(pipe_writer);
    if (res < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        close(pipe_reader);
        return;
    }

    int inject_process_timeout_ms = 1000;
    dd_preload_alarm_t alarm = {0};
    dd_preload_setup_alarm(ctx, &alarm, inject_process_timeout_ms);
    if (ctx->is_error)
    {
        close(pipe_reader);
        return;
    }
    dd_preload_read_to_end(pipe_reader, process_out);
    dd_preload_debug_println(ctx, "done waiting!");
    dd_preload_disarm_alarm(ctx, &alarm);
    if (ctx->is_error)
    {
        dd_preload_debug_println(ctx, "error while disarming alarm");
        dd_preload_debug_println(ctx, ctx->error);
        // we continue because what can we do?
        ctx->is_error = 0;
    }
    res = close(pipe_reader);
    if (res < 0)
    {
        dd_preload_debug_println(ctx, "failed to close read end of the pipe");
        ctx->is_error = 1;
        return;
    }
    // Kill the fork pid for good measure
    // Ignore the result, because this will usually fail if the process already exited
    kill(child_pid, SIGKILL);

    int fork_status = 0;
    res = waitpid(child_pid, &fork_status, 0);
    if (res < 0)
    {
        dd_preload_debug_println(ctx, "failed to wait on inject process");
        ctx->is_error = 1;
        return;
    }
    if (WIFEXITED(fork_status))
    {
        int exit_status = WEXITSTATUS(fork_status);
        if (exit_status != 0)
        {
            if (ctx->is_debug)
            {
                fprintf(stderr, "[datadog_preload_hook] inject process exited with error %d\n", exit_status);
            }
            ctx->is_error = 1;
            return;
        }
    }
    else if (WIFSIGNALED(fork_status))
    {
        // We don't want to set the error flag here.
        //
        // This case (killed by signal) is going to happen most of the time because the inject process
        // received a SIGKILL from timing out
        // But since the blocking operation is sending telmetry, we might very well have received
        // injection commands properly, before hitting the timeout.
        // So we just log the error without bubbling it up, and will try to parse the output of the
        // inject process.
        if (ctx->is_debug)
        {
            fprintf(stderr, "[datadog_preload_hook] inject process killed by signal %d\n", WTERMSIG(fork_status));
        }
    }
}

static void dd_preload_spawn_with_stdout(dd_preload_ctx_t *ctx, char *file, char **args, char **envs, dd_preload_buf_t *process_out)
{
    int res = 0;
    int pipes[2] = {0};
    res = pipe(pipes);
    if (res < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        return;
    }

    if (ctx->is_debug)
    {
        fprintf(stderr, "[datadog_preload_hook] executing %s\n", file);
    }
    pid_t child_pid = fork();
    if (child_pid < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        return;
    }
    if (child_pid == 0)
    {
        // We are the child
        dd_preload_spawn_do_child(ctx, file, args, envs, pipes);
        // If we reach there we failed the execve.
        exit(1);
    }
    dd_preload_spawn_do_parent(ctx, process_out, pipes, child_pid);
}

extern char **environ;

// dd_preload_environ_len computes the length of a NULL terminated array of char arrays
// It returns the number of items in the array.
// * envs should be null-terminated
static size_t dd_preload_environ_len(char **envs)
{
    size_t len = 0;
    while (envs[len] != NULL)
    {
        ++len;
    }
    return len;
}

// dd_preload_add_extra_envs
// Copies the env variable from current_envs and extra_envs into a new null-terminated array.
// * current_envs should be null-terminated
// * extra_envs doesn't have to be null-terminated
//
// The output of this function is a null-terminated array, and should be freed
static char **dd_preload_add_extra_envs(dd_preload_ctx_t *ctx, char **current_envs, char **extra_envs, size_t extra_envs_len)
{
    size_t current_envs_len = dd_preload_environ_len(current_envs);

    // Allocate 1 extra for the null terminator
    char **new_envs = malloc((current_envs_len + extra_envs_len + 1) * sizeof(char *));
    if (new_envs == NULL) {
        ctx->is_error = 1;
        return NULL;
    }
    for (size_t i = 0; i < current_envs_len; i++)
    {
        new_envs[i] = current_envs[i];
    }
    for (size_t i = 0; i < extra_envs_len; i++)
    {
        new_envs[current_envs_len + i] = extra_envs[i];
    }
    new_envs[current_envs_len + extra_envs_len] = NULL;
    return new_envs;
}

#ifndef INSTALL_PATH
#define INSTALL_PATH ""
#endif

#define PROCESS_PATH INSTALL_PATH "/inject/process"
#define INJECT_PROCESS_CMD "inject"


static void dd_preload_run_process(dd_preload_ctx_t *ctx, dd_preload_buf_t *process_out)
{
    char *path = (char *)PROCESS_PATH;
    char *args[3] = {
        path,
        (char *)INJECT_PROCESS_CMD,
        NULL,
    };
    // This env variable is added so that there is no risk of falling into a loop
    // of injection if the inject process ended up as instrumentable.
    char *new_envs[1] = {
        (char *)"DD_INSTRUMENT_SERVICE_WITH_APM=false",
    };
    char **envs = dd_preload_add_extra_envs(ctx, environ, new_envs, 1);
    if (ctx->is_error || envs == NULL) {
        return;
    }

    dd_preload_spawn_with_stdout(ctx, path, args, envs, process_out);
    free(envs);
}

// dd_preload_decode_u16 reads a big endian encoded 2 byte unsigned integer
static size_t dd_preload_decode_u16(dd_preload_ctx_t *ctx, dd_preload_buf_t buf, size_t offset, u_int16_t *out)
{
    const size_t width = 2;
    char *len = dd_preload_slice(ctx, buf, offset, width);
    if (ctx->is_error)
    {
        return 0;
    }
    for (size_t i = 0; i < width; i++)
    {
        *out = (u_int16_t)(*out << 8);
        // len is of length width
        *out = (u_int16_t)(*out + len[i]);
    }
    return offset + width;
}

// dd_preload_decode_u16 reads a big endian encoded 4 byte unsigned integer
static size_t dd_preload_decode_u32(dd_preload_ctx_t *ctx, dd_preload_buf_t buf, size_t offset, u_int32_t *out)
{
    const size_t width = 4;
    char *len = dd_preload_slice(ctx, buf, offset, width);
    if (ctx->is_error)
    {
        return 0;
    }
    for (size_t i = 0; i < width; i++)
    {
        *out <<= (u_int16_t)8;
        // len is of length width
        *out += (u_int32_t)len[i];
    }
    return offset + width;
}

// dd_preload_mp_read_array_length reads the length of a messagepack array
// Byte range taken from https://github.com/msgpack/msgpack/blob/master/spec.md
static size_t dd_preload_mp_read_array_length(dd_preload_ctx_t *ctx, dd_preload_buf_t buf, size_t offset, size_t *array_len)
{
    char type_marker = dd_preload_get(ctx, buf, offset);
    if (ctx->is_error)
    {
        return 0;
    }
    offset += 1;
    if (0x90 <= type_marker && type_marker <= 0x9f)
    {
        *array_len = type_marker & 0xf;
    }
    else if (type_marker == 0xdc)
    {
        u_int16_t len = 0;
        offset = dd_preload_decode_u16(ctx, buf, offset, &len);
        if (ctx->is_error)
        {
            return 0;
        }
        *array_len = len;
    }
    else if (type_marker == 0xdd)
    {
        u_int32_t len = 0;
        offset = dd_preload_decode_u32(ctx, buf, offset, &len);
        if (ctx->is_error)
        {
            return 0;
        }
        *array_len = len;
    }
    else
    {
        ctx->is_error = 1;
        ctx->error = "unexpected type marker while reading array len";
        return 0;
    }

    return offset;
}

// dd_preload_mp_read_bin_len reads the length of a messagepack binary array
// Byte range taken from https://github.com/msgpack/msgpack/blob/master/spec.md
static size_t dd_preload_mp_read_bin_len(dd_preload_ctx_t *ctx, dd_preload_buf_t buf, size_t offset, size_t *str_len)
{
    char type_marker = dd_preload_get(ctx, buf, offset);
    if (ctx->is_error)
    {
        return 0;
    }
    offset += 1;
    if (type_marker == 0xc4)
    {
        *str_len = dd_preload_get(ctx, buf, offset);
        if (ctx->is_error)
        {
            return 0;
        }
        offset += 1;
    }
    else if (type_marker == 0xc5)
    {
        u_int16_t len = 0;
        offset = dd_preload_decode_u16(ctx, buf, offset, &len);
        if (ctx->is_error)
        {
            return 0;
        }
        *str_len = len;
    }
    else if (type_marker == 0xc6)
    {
        u_int32_t len = 0;
        offset = dd_preload_decode_u32(ctx, buf, offset, &len);
        if (ctx->is_error)
        {
            return 0;
        }
        *str_len = len;
    }
    else
    {
        ctx->is_error = 1;
        ctx->error = "unexpected type marker while reading str len";
        return 0;
    }
    return offset;
}

// dd_preload_mp_read_env_item reads a tuple [key: str, value: str] and sets the out parameters to slices of the original buffer
static size_t dd_preload_mp_read_env_item(dd_preload_ctx_t *ctx, dd_preload_buf_t buf, size_t offset, dd_preload_buf_t *out_key, dd_preload_buf_t *out_value)
{
    size_t env_tuple_len = 0;
    offset = dd_preload_mp_read_array_length(ctx, buf, offset, &env_tuple_len);
    if (ctx->is_error)
    {
        return 0;
    }
    if (env_tuple_len != 2)
    {
        ctx->is_error = 1;
        ctx->error = "invalid env tuple length";
        return 0;
    }
    for (int i = 0; i < 2; i++)
    {
        size_t str_len = 0;
        offset = dd_preload_mp_read_bin_len(ctx, buf, offset, &str_len);
        if (ctx->is_error)
        {
            return 0;
        }
        char *data = dd_preload_slice(ctx, buf, offset, str_len);
        if (ctx->is_error)
        {
            return 0;
        }
        offset += str_len;

        dd_preload_buf_t str_buf = {
            .data = data,
            .len = str_len,
        };
        if (i == 0)
        {
            *out_key = str_buf;
        }
        else if (i == 1)
        {
            *out_value = str_buf;
        }
    }
    return offset;
}

static void dd_preload_set_envs(dd_preload_ctx_t *ctx, dd_preload_buf_t buf)
{
    size_t offset = 0;
    size_t array_len = 0;
    offset = dd_preload_mp_read_array_length(ctx, buf, offset, &array_len);
    if (ctx->is_error)
    {
        return;
    }
    for (size_t i = 0; i < array_len; i++)
    {
        dd_preload_buf_t key_buf = {0};
        dd_preload_buf_t value_buf = {0};
        offset = dd_preload_mp_read_env_item(ctx, buf, offset, &key_buf, &value_buf);
        if (ctx->is_error)
        {
            return;
        }

        if (key_buf.len > ENV_MAX_SIZE || value_buf.len > ENV_MAX_SIZE)
        {
            ctx->is_error = 1;
        }

        // Copy the key and value to have null-terminated string
        char key[ENV_MAX_SIZE + 1] = {0};
        memcpy(key, key_buf.data, key_buf.len);
        key[key_buf.len] = '\0';

        char value[ENV_MAX_SIZE + 1] = {0};
        memcpy(value, value_buf.data, value_buf.len);
        value[value_buf.len] = '\0';

        setenv(key, value, 1);
    }
}

static void __attribute__((constructor)) init_datadog(void)
{
    dd_preload_ctx_t ctx = {
        .is_debug = 0,
        .is_error = 0,
        .error = NULL,
    };

    ctx.is_debug = dd_preload_is_debug();
    dd_preload_debug_println(&ctx, "debug flag set, running injection");
    if (!dd_preload_is_enabled())
    {
        dd_preload_debug_println(&ctx, "disabled flag set, not injecting");
        return;
    }

    char processing_out_buf[PROCESSING_OUT_BUF_SIZE] = {0};
    dd_preload_buf_t processing_out = {
        .data = processing_out_buf,
        .len = PROCESSING_OUT_BUF_SIZE,
    };

    dd_preload_run_process(&ctx, &processing_out);
    if (ctx.is_error)
    {
        dd_preload_debug_println(&ctx, "error while running inject process");
        dd_preload_debug_println(&ctx, ctx.error);
        return;
    }

    dd_preload_set_envs(&ctx, processing_out);
    if (ctx.is_error)
    {
        dd_preload_debug_println(&ctx, "error while setting envs");
        dd_preload_debug_println(&ctx, ctx.error);
    }
}
