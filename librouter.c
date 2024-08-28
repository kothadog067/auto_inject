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
 * We should restrict the use of null-terminated char* as much as possible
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

#define debug_print(ctx, ...)             \
    {                                     \
        if ((ctx)->is_debug)              \
            fprintf(stderr, __VA_ARGS__); \
    }

// 64KiB
#define PROCESSING_OUT_BUF_SIZE 65536

// Max length of a env key or value, _without the null-terminator_
// 8KiB - 1
#define ENV_MAX_SIZE 8191

#define PROCESS_CMD_TIMEOUT_EXIT_CODE 52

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

static void dd_preload_execve_process(dd_preload_ctx_t *ctx, char *file, char **args, int stdout_pipes[2])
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

    setenv("DD_INSTRUMENT_SERVICE_WITH_APM", "false", 1);

    res = execv(file, args);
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

static void dd_preload_spawn_do_child(dd_preload_ctx_t *ctx, char *file, char **args, int pipes[2])
{
    dd_preload_execve_process(ctx, file, args, pipes);
    debug_print(ctx, "[datadog_preload_hook] executing the inject process failed\n");
    if (ctx->is_error)
    {
        debug_print(ctx, "[datadog_preload_hook] error: \n");
        if (ctx->error != NULL)
        {
            debug_print(ctx, "[datadog_preload_hook] %s\n", ctx->error);
        }
    }
    else
    {
        debug_print(ctx, "[datadog_preload_hook] no error flag set ???\n");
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

    dd_preload_read_to_end(pipe_reader, process_out);
    debug_print(ctx, "[datadog_preload_hook] done waiting!\n");

    res = close(pipe_reader);
    if (res < 0)
    {
        debug_print(ctx, "[datadog_preload_hook] failed to close read end of the pipe\n");
        ctx->is_error = 1;
        return;
    }

    int fork_status = 0;
    res = waitpid(child_pid, &fork_status, 0);
    if (res < 0)
    {
        debug_print(ctx, "[datadog_preload_hook] failed to wait on inject process\n");
        ctx->is_error = 1;
        return;
    }
    if (WIFEXITED(fork_status))
    {
        int exit_status = WEXITSTATUS(fork_status);
        if (exit_status != 0)
        {
            debug_print(ctx, "[datadog_preload_hook] inject process exited with error %d\n", exit_status);
            // We don't want to set the error flag if the error code is the one used by the timeout.
            //
            // This case is going to happen most of the time because the inject process timed out
            // But since the only and last blocking operation is sending telmetry, we will have received
            // injection commands properly, before hitting the timeout.
            // So we just log the error without bubbling it up, and will try to parse the output of the
            // inject process.
            if (exit_status != PROCESS_CMD_TIMEOUT_EXIT_CODE)
            {
                ctx->is_error = 1;
            }
            return;
        }
    }
    else if (WIFSIGNALED(fork_status))
    {
        debug_print(ctx, "[datadog_preload_hook] inject process killed by signal %d\n", WTERMSIG(fork_status));
        ctx->is_error = 1;
        return;
    }
}

static void dd_preload_spawn_with_stdout(dd_preload_ctx_t *ctx, char *file, char **args, dd_preload_buf_t *process_out)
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
        debug_print(ctx, "[datadog_preload_hook] executing %s\n", file);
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
        dd_preload_spawn_do_child(ctx, file, args, pipes);
        // If we reach there we failed the execve.
        exit(1);
    }
    dd_preload_spawn_do_parent(ctx, process_out, pipes, child_pid);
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

    dd_preload_spawn_with_stdout(ctx, path, args, process_out);
}

// dd_preload_decode_u64 reads a big endian encoded 8 byte unsigned integer
static u_int64_t dd_preload_decode_u64(dd_preload_ctx_t *ctx, dd_preload_buf_t buf, u_int64_t offset, u_int64_t *out)
{
    const size_t width = 8;
    char *len = dd_preload_slice(ctx, buf, offset, width);
    if (ctx->is_error)
    {
        return 0;
    }
    for (size_t i = 0; i < width; i++)
    {
        *out = *out << (u_int64_t)8;
        // len is of length width
        *out = *out + (u_int64_t)(len[i]);
    }
    return offset + width;
}

// dd_preload_read_str reads a length prefixed str. In case of success the out buffer is a slice
// of the input buffer.
// We check that the last character of the string is equal to null, so it can be used as a C string
// without extra copying
static u_int64_t dd_preload_read_null_terminated_str(dd_preload_ctx_t *ctx, dd_preload_buf_t buf, u_int64_t offset, dd_preload_buf_t *out_str)
{
    u_int64_t str_len = 0;
    offset = dd_preload_decode_u64(ctx, buf, offset, &str_len);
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
    if (str_len == 0)
    {
        debug_print(ctx, "[datadog_preload_hook] tried to deserialize invalid string, it's length is zero\n");
        ctx->is_error = 1;
        return 0;
    }
    char last_byte = dd_preload_get(ctx, str_buf, str_len - 1);
    if (ctx->is_error)
    {
        return 0;
    }
    if (last_byte != '\0')
    {
        debug_print(ctx, "[datadog_preload_hook] tried to deserialize invalid string, it is not null-terminated\n");
        ctx->is_error = 1;
        return 0;
    }
    *out_str = str_buf;

    return offset;
}

// dd_preload_set_envs parses the output of the inject process and sets env variables from it.
//
// The ouput is encoded with the following format:
// <output> := <length> <env>{length}
// <env> := <env_name> <env_value>
// <env_name> := <string>
// <env_value> := <string>
// <string> := <length> BYTE{length - 1} 0x00
// <length> := 8 byte unsigned integer, big endian encoded
static void dd_preload_set_envs(dd_preload_ctx_t *ctx, dd_preload_buf_t buf)
{
    u_int64_t offset = 0;
    u_int64_t array_len = 0;
    // Read the number of envs in the list
    offset = dd_preload_decode_u64(ctx, buf, offset, &array_len);
    if (ctx->is_error)
    {
        return;
    }
    for (u_int64_t i = 0; i < array_len; i++)
    {
        dd_preload_buf_t key_buf = {0};
        dd_preload_buf_t value_buf = {0};
        offset = dd_preload_read_null_terminated_str(ctx, buf, offset, &key_buf);
        if (ctx->is_error)
        {
            return;
        }
        offset = dd_preload_read_null_terminated_str(ctx, buf, offset, &value_buf);
        if (ctx->is_error)
        {
            return;
        }

        // This is valid because dd_preload_read_null_terminated_str ensures
        // that there is a null-terminator at the end of the key and value
        setenv(key_buf.data, value_buf.data, 1);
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
    debug_print(&ctx, "[datadog_preload_hook] debug flag set, running injection\n");
    if (!dd_preload_is_enabled())
    {
        debug_print(&ctx, "[datadog_preload_hook] disabled flag set, not injecting\n");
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
        debug_print(&ctx, "[datadog_preload_hook] error while running inject process\n[datadog_preload_hook] %s\n", ctx.error);
        return;
    }

    dd_preload_set_envs(&ctx, processing_out);
    if (ctx.is_error)
    {
        debug_print(&ctx, "[datadog_preload_hook] error while setting envs\n");
        if (ctx.error != NULL)
        {
            debug_print(&ctx, "[datadog_preload_hook] %s\n", ctx.error)
        }
    }
}
