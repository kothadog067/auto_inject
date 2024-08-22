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

struct dd_preload_ctx_t
{
    // debug flag
    int is_debug;
    // error flag, not zero if we encountered an error
    int is_error;
    // A static string describing the error. It
    const char *error;
} typedef dd_preload_ctx_t;

void dd_preload_ctx_set_errno(dd_preload_ctx_t *ctx)
{
    ctx->is_error = 1;
    ctx->error = strerror(errno);
}

static int dd_preload_is_falsy(const char *str)
{
    return strcmp(str, "false") || strcmp(str, "FALSE") || strcmp(str, "0") || strcmp(str, "n") || strcmp(str, "N");
}

static int dd_preload_is_debug(void)
{
    const char *debug_env = getenv("DD_APM_INSTRUMENTATION_DEBUG");
    return debug_env != NULL && !dd_preload_is_falsy(debug_env);
}

static bool dd_preload_is_enabled(void)
{
    const char *enabled_env = getenv("DD_INSTRUMENT_SERVICE_WITH_APM");
    return enabled_env == NULL || !dd_preload_is_falsy(enabled_env);
}

static void dd_preload_debug_print(dd_preload_ctx_t *ctx, const char *message)
{
    if (ctx->is_debug && message != NULL)
    {
        fprintf(stderr, "%s\n", message);
    }
}

struct dd_preload_alarm
{
    struct sigaction old_sigaction;
    struct itimerval old_itimerval;
} typedef dd_preload_alarm_t;

static void dd_preload_setup_alarm(dd_preload_ctx_t *ctx, dd_preload_alarm_t *alarm, int timeout_ms)
{
    int res = 0;
    struct sigaction new_action = {0};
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
    // Restore previous signal handler
    int res = sigaction(SIGALRM, &alarm->old_sigaction, NULL);
    if (res < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        return;
    }
}

static void dd_preload_execve_process(dd_preload_ctx_t *ctx, char *file, char **args, char **envs, int stdout_pipes[2])
{
    int res = 0;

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
    res = execve(file, args, envs);
    if (res < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        return;
    }
}

typedef struct dd_preload_buf_t
{
    char *data;
    size_t len;
} dd_preload_buf_t;

// dd_preload_buf_to_str allocates a new char* with one extra character for the null
// terminator and copy the buffer to this newly allocated string, with the null terminator
static char *dd_preload_buf_to_str(dd_preload_buf_t buf)
{
    char *str = malloc(buf.len + 1);
    memcpy(str, buf.data, buf.len);
    str[buf.len] = 0;
    return str;
}

// dd_preload_read_to_end reads from the buffer and returns a variable size buffer.
// It reads until it reaches EOF, or the first error and returns what it has read until then.
// The buffer capacity is doubled everytime length reaches capacity.
//
// In particular, it is interrupted by EINTR, and doesn't return an error in this case
static dd_preload_buf_t dd_preload_read_to_end(int reader_fd)
{
    size_t buf_capacity = 4096, buf_len = 0;
    char *buf = malloc(buf_capacity);

    ssize_t bytes_read = 0;
    while (true)
    {
        bytes_read = read(reader_fd, &buf[buf_len], buf_capacity - buf_len);
        if (bytes_read <= 0)
        {
            break;
        }
        buf_len += bytes_read;
        if (buf_capacity == buf_len)
        {
            buf = realloc(buf, buf_capacity * 2);
        }
    }
    return (dd_preload_buf_t){
        .data = buf,
        .len = buf_len,
    };
}

static dd_preload_buf_t dd_preload_spawn_with_stdout(dd_preload_ctx_t *ctx, char *file, char **args, char **envs)
{
    int res = 0;
    int pipes[2] = {0};
    res = pipe(pipes);
    if (res < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        return (dd_preload_buf_t){0};
    }

    pid_t fork_pid = fork();
    if (fork_pid < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        return (dd_preload_buf_t){0};
    }
    if (fork_pid == 0)
    {
        // We are the fork
        dd_preload_execve_process(ctx, file, args, envs, pipes);
        dd_preload_debug_print(ctx, "executing the inject process failed");
        if (ctx->is_error)
        {
            dd_preload_debug_print(ctx, "error: ");
            dd_preload_debug_print(ctx, ctx->error);
        }
        else
        {
            dd_preload_debug_print(ctx, "no error flag set ???");
        }
        // If we reach there we failed the execve.
        exit(1);
    }

    int pipe_reader = pipes[0], pipe_writer = pipes[1];
    res = close(pipe_reader);
    if (res < 0)
    {
        dd_preload_ctx_set_errno(ctx);
        close(pipe_writer);
        return (dd_preload_buf_t){0};
    }

    dd_preload_alarm_t alarm = {0};
    dd_preload_setup_alarm(ctx, &alarm, 1000);
    if (ctx->is_error)
    {
        return (dd_preload_buf_t){0};
    }
    dd_preload_buf_t buf = dd_preload_read_to_end(pipe_writer);
    dd_preload_disarm_alarm(ctx, &alarm);
    if (ctx->is_error)
    {
        dd_preload_debug_print(ctx, "error while disarming alarm");
        dd_preload_debug_print(ctx, ctx->error);
        // we continue because what can we do?
        ctx->is_error = 0;
    }
    return buf;
}

#define INJECT_PROCESS_PATH ""

static dd_preload_buf_t dd_preload_run_process(dd_preload_ctx_t *ctx)
{
    char *path = (char *)INJECT_PROCESS_PATH;
    char *args[2] = {
        path,
        NULL,
    };
    char *envs[1] = {
        NULL,
    };
    return dd_preload_spawn_with_stdout(ctx, path, args, envs);
}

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
    if (idx + slice_len >= buf.len)
    {
        ctx->is_error = 1;
        ctx->error = "out of bound buffer slice";
        return NULL;
    }
    return &buf.data[idx];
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
        *out <<= 8;
        *out += (u_int16_t)(len[i]);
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
        *out <<= 8;
        *out += (u_int32_t)(len[i]);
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
    if (0x80 <= type_marker && type_marker <= 0x8f)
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

        char *key = dd_preload_buf_to_str(key_buf);
        char *value = dd_preload_buf_to_str(value_buf);
        setenv(key, value, 1);
        free(key);
        free(value);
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
    dd_preload_debug_print(&ctx, "debug flag set, running injection");
    if (!dd_preload_is_enabled())
    {
        dd_preload_debug_print(&ctx, "disabled flag set, not injecting");
        return;
    }

    dd_preload_buf_t stdout = dd_preload_run_process(&ctx);
    if (ctx.is_error)
    {
        dd_preload_debug_print(&ctx, "error while running inject process");
        dd_preload_debug_print(&ctx, ctx.error);
        free(stdout.data);
        return;
    }
    dd_preload_set_envs(&ctx, stdout);
    if (ctx.is_error)
    {
        dd_preload_debug_print(&ctx, "error while setting envs");
        dd_preload_debug_print(&ctx, ctx.error);
    }

    free(stdout.data);
}
