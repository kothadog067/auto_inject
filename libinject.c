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
#include <limits.h>

/*
 # Datadog LD_PRELOAD hook:

 This code will potentially be loaded and run in all processes of hundred thousand hosts, so
 we need to be extra carreful to not introduce or vulnerability or bugs.
 To ensure safety we need to enforce a few rules:

 ## Symbol visibility:
 Since we use LD_PRELOAD, any visible symbol will overwrite similarly named symbols in
 customer applications.
\ * All functions defined  should be marked as static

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
    ctx_t *ctx as first parameter
 * After all functions ctx_t *ctx, the error flag should be checked

*/

#define debug_println(ctx, ...)                         \
    {                                                   \
        if ((ctx)->is_debug)                            \
        {                                               \
            fprintf(stderr, "[datadog_preload_hook] "); \
            fprintf(stderr, __VA_ARGS__);               \
            fprintf(stderr, "\n");                      \
        }                                               \
    }

// 64KiB
#define PROCESSING_OUT_BUF_SIZE 65536

#define PROCESS_CMD_TIMEOUT_EXIT_CODE 52

typedef struct ctx_t
{
    // debug flag
    int is_debug;
    // error flag, not zero if we encountered an error
    int is_error;
    // A static string describing the error.
    const char *error;
} ctx_t;

void ctx_set_errno(ctx_t *ctx)
{
    ctx->is_error = 1;
    ctx->error = strerror(errno);
}

// str should be null terminated
static int is_falsy(const char *str)
{
    return strcmp(str, "false") == 0 || strcmp(str, "FALSE") == 0 || strcmp(str, "0") == 0 || strcmp(str, "n") == 0 || strcmp(str, "N") == 0;
}

static int is_debug(void)
{
    const char *debug_env = getenv("DD_APM_INSTRUMENTATION_DEBUG");
    return debug_env != NULL && !is_falsy(debug_env);
}

static int is_enabled(void)
{
    const char *enabled_env = getenv("DD_INSTRUMENT_SERVICE_WITH_APM");
    return enabled_env == NULL || !is_falsy(enabled_env);
}

static void setup_child_process_std_fds(ctx_t *ctx, int stdout_pipes[2])
{
    int res = 0;

    // stdout_pipes is of length 2
    int pipe_reader = stdout_pipes[0], pipe_writer = stdout_pipes[1];
    res = close(pipe_reader);
    if (res < 0)
    {
        ctx_set_errno(ctx);
        return;
    }

    // Close STDIN in order to make sure we don't inadvertantly read from it in the go code
    // and interact with the injected process
    res = close(STDIN_FILENO);
    if (res < 0)
    {
        ctx_set_errno(ctx);
        return;
    }

    // Setup the pipe writer as STDOUT
    res = dup2(pipe_writer, STDOUT_FILENO);
    if (res < 0)
    {
        ctx_set_errno(ctx);
        return;
    }

    // If we are not in debug mode, drop STDERR by directing it to /dev/null
    if (!ctx->is_debug)
    {
        int devnull_fd = open("/dev/null", O_RDONLY);
        if (devnull_fd < 0)
        {
            ctx_set_errno(ctx);
            return;
        }
        res = dup2(devnull_fd, STDERR_FILENO);
        if (res < 0)
        {
            ctx_set_errno(ctx);
            return;
        }
    }
}

static void setup_and_execv_go_bin(ctx_t *ctx, char *file, char **args, int stdout_pipes[2])
{
    int res = 0;

    setup_child_process_std_fds(ctx, stdout_pipes);
    if (ctx->is_error)
    {
        return;
    }

    setenv("DD_INSTRUMENT_SERVICE_WITH_APM", "false", 1);

    res = execv(file, args);
    if (res < 0)
    {
        ctx_set_errno(ctx);
        return;
    }
}

// buf_t contains a char* which is valid over the associated length
// The data can be either owned, in which case i needs to be free-d after use
// or a slice of another buffer.
typedef struct buf_t
{
    char *data;
    size_t len;
} buf_t;

static char buf_get(ctx_t *ctx, buf_t buf, size_t idx)
{
    if (idx >= buf.len)
    {
        ctx->is_error = 1;
        ctx->error = "out of bound buffer access";
        return 0;
    }
    return buf.data[idx];
}

static char *buf_slice(ctx_t *ctx, buf_t buf, size_t idx, size_t slice_len)
{
    if (idx + slice_len > buf.len)
    {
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
static void read_to_end(int reader_fd, buf_t *process_out)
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

static void spawn_do_child(ctx_t *ctx, char *file, char **args, int pipes[2])
{
    setup_and_execv_go_bin(ctx, file, args, pipes);
    debug_println(ctx, "executing the inject process failed");
    if (ctx->is_error)
    {
        debug_println(ctx, "error: %s", ctx->error ? ctx->error : "error is missing");
    }
    else
    {
        debug_println(ctx, "no error flag set ???");
    }
}

static void spawn_do_parent(ctx_t *ctx, buf_t *process_out, int pipes[2], pid_t child_pid)
{
    int res = 0;
    // pipes length is 2
    int pipe_reader = pipes[0], pipe_writer = pipes[1];
    res = close(pipe_writer);
    if (res < 0)
    {
        ctx_set_errno(ctx);
        close(pipe_reader);
        return;
    }

    read_to_end(pipe_reader, process_out);
    debug_println(ctx, "done waiting!");

    res = close(pipe_reader);
    if (res < 0)
    {
        debug_println(ctx, "failed to close read end of the pipe");
        ctx->is_error = 1;
        return;
    }

    int fork_status = 0;
    res = waitpid(child_pid, &fork_status, 0);
    if (res < 0)
    {
        debug_println(ctx, "failed to wait on inject process");
        ctx->is_error = 1;
        return;
    }
    if (WIFEXITED(fork_status))
    {
        int exit_status = WEXITSTATUS(fork_status);
        if (exit_status != 0)
        {
            debug_println(ctx, "inject process exited with error %d", exit_status);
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
                ctx->error = "inject process error";
            }
            return;
        }
    }
    else if (WIFSIGNALED(fork_status))
    {
        debug_println(ctx, "inject process killed by signal %d", WTERMSIG(fork_status));
        ctx->is_error = 1;
        ctx->error = "inject process error";
        return;
    }
}

#ifndef INSTALL_PATH
#error INSTALL_PATH is not set.
#endif

#define PROCESS_PATH INSTALL_PATH "/inject/process"
#define INJECT_PROCESS_CMD "inject"

static void spawn_with_stdout(ctx_t *ctx, buf_t *process_out)
{

    char *path = (char *)PROCESS_PATH;
    char *args[3] = {
        path,
        (char *)INJECT_PROCESS_CMD,
        NULL,
    };

    int res = 0;
    int pipes[2] = {0};
    res = pipe(pipes);
    if (res < 0)
    {
        ctx_set_errno(ctx);
        return;
    }

    debug_println(ctx, "executing %s", path);
    pid_t child_pid = fork();
    if (child_pid < 0)
    {
        ctx_set_errno(ctx);
        return;
    }
    if (child_pid == 0)
    {
        // We are the child
        spawn_do_child(ctx, path, args, pipes);
        // If we reach there we failed the execve.
        exit(1);
    }
    spawn_do_parent(ctx, process_out, pipes, child_pid);
}

// decode_u64 reads a big endian encoded 8 byte unsigned integer
static u_int64_t decode_u64(ctx_t *ctx, buf_t buf, u_int64_t offset, u_int64_t *out)
{
    const size_t width = 8;
    char *len = buf_slice(ctx, buf, offset, width);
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

// read_str reads a length prefixed str. In case of success the out buffer is a slice
// of the input buffer.
// We check that the last character of the string is equal to null, so it can be used as a C string
// without extra copying
static u_int64_t read_null_terminated_str(ctx_t *ctx, buf_t buf, u_int64_t offset, buf_t *out_str)
{
    u_int64_t str_len = 0;
    offset = decode_u64(ctx, buf, offset, &str_len);
    if (ctx->is_error)
    {
        return 0;
    }
    char *data = buf_slice(ctx, buf, offset, str_len);
    if (ctx->is_error)
    {
        return 0;
    }
    offset += str_len;

    buf_t str_buf = {
        .data = data,
        .len = str_len,
    };
    if (str_len == 0)
    {
        ctx->is_error = 1;
        ctx->error = "tried to deserialize invalid string with length zero";
        return 0;
    }
    char last_byte = buf_get(ctx, str_buf, str_len - 1);
    if (ctx->is_error)
    {
        return 0;
    }
    if (last_byte != '\0')
    {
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
// <number_of_env_items> and <number_of_following_bytes> are 8 byte unsigned integer, big endian encoded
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
static int parse_and_set_envs(ctx_t *ctx, buf_t buf)
{
    u_int64_t offset = 0;
    u_int64_t array_len = 0;
    int need_execv = 0;

    // Read the number of envs in the list
    offset = decode_u64(ctx, buf, offset, &array_len);
    if (ctx->is_error)
    {
        return need_execv;
    }
    for (u_int64_t i = 0; i < array_len; i++)
    {
        buf_t key_buf = {0};
        buf_t value_buf = {0};
        offset = read_null_terminated_str(ctx, buf, offset, &key_buf);
        if (ctx->is_error)
        {
            return need_execv;
        }
        offset = read_null_terminated_str(ctx, buf, offset, &value_buf);
        if (ctx->is_error)
        {
            return need_execv;
        }

        // This is valid because read_null_terminated_str ensures
        // that there is a null-terminator at the end of the key and value
        setenv(key_buf.data, value_buf.data, 1);
        if (strcmp(key_buf.data, "LD_PRELOAD") == 0)
        {
            // We need to re-exec to set the LD_PRELOAD value
            need_execv = 1;
        }
    }

    return need_execv;
}

char** read_cmdline_into_argv(ctx_t *ctx) {
    FILE *fp = fopen("/proc/self/cmdline", "rb");
    if (!fp) {
        ctx->is_error = 1;
        ctx->error = "failed to read /proc/self/cmdline";
        return NULL;
    }

    // We don't know how long the args will be, so need to expand the buffer dynamically
    // We start with a buffer of 1024 bytes
    size_t buffer_size = 1024;
    char *buffer = (char *)malloc(buffer_size * sizeof(char));
    if (!buffer) {
        ctx->is_error = 1;
        ctx->error = "failed to malloc for reading /proc/self/cmdline";
        fclose(fp);
        return NULL;
    }

    size_t length = 0;
    size_t bytes_read;

    while ((bytes_read = fread(buffer + length, sizeof(char), buffer_size - length, fp)) > 0) {
        length += bytes_read;

        // If the buffer is full, resize it
        if (length == buffer_size) {
            buffer_size *= 2; // Double the buffer size
            char *new_buffer = realloc(buffer, buffer_size);
            if (!new_buffer) {
                ctx->is_error = 1;
                ctx->error = "failed to resize malloc for reading /proc/self/cmdline";
                fclose(fp);
                return NULL;
            }
            buffer = new_buffer;
        }
    }

    if (ferror(fp)) {
        ctx->is_error = 1;
        ctx->error = "error reading /proc/self/cmdline";
        fclose(fp);
        return NULL;
    }

    fclose(fp);

    if(buffer_size == length) {
        // we still need one more byte for the null terminator
        // so this is irritating but we need to resize the buffer
        buffer_size++;
        char *new_buffer = realloc(buffer, buffer_size);
        if (!new_buffer) {
            ctx->is_error = 1;
            ctx->error = "failed to resize malloc for appending null char to /proc/self/cmdline";
            return NULL;
        }
        buffer = new_buffer;
    }

    // Ensure the buffer is null-terminated
    buffer[length] = '\0';

    // Count the number of arguments
    size_t argc = 0;
    for (size_t i = 0; i < length; i++) {
        if (buffer[i] == '\0') {
            argc++;
        }
    }

    // Allocate the argv array (including an extra for the null terminator
    char **argv = (char **)malloc((argc + 1) * sizeof(char *));
    if (!argv) {
        ctx->is_error = 1;
        ctx->error = "failed to malloc creating argv of /proc/self/cmdline";
        free(buffer);
        return NULL;
    }

    // Fill the argv array with pointers to the arguments
    argv[0] = buffer;
    size_t arg_idx = 1;

    // We use length-1 because we know the final byte is a null terminator
    // and we don't want to count that as an argument
    for (size_t i = 0; arg_idx < argc && i < length - 1; i++) {
        if (buffer[i] == '\0') {
            // set the next argument pointer to the address of the _next_ byte
            // (i.e. the start of the next argument)
            argv[arg_idx] = &buffer[i + 1];
            arg_idx++;
        }
    }

    if (arg_idx != argc) {
        ctx->is_error = 1;
        ctx->error = "failed to parse /proc/self/cmdline";
        free(buffer);
        free(argv);
        return NULL;
    }

    argv[argc] = NULL;

    return argv;
}

static void execv_self(ctx_t *ctx, char *pid)
{
    debug_println(ctx, "re-exec required");
    setenv("DD_INTERNAL_FORCE_EXEC", pid, 1);

    char path[PATH_MAX];

    // Read the executable path
    ssize_t len = readlink("/proc/self/exe", path, sizeof(path) - 1);
    if (len == -1) {
        ctx->is_error = 1;
        ctx->error = "failed to read /proc/self/exe";
        return;
    }
    path[len] = '\0';

    // Read the command-line arguments
    char **argv = read_cmdline_into_argv(ctx);

    if(!argv) {
        return;
    }

    execv(path, argv);

    // If execv returns, there was an error
     ctx->is_error = 1;
     ctx->error = "returned from execv re-execution";
}

static void __attribute__((constructor)) init_datadog(void)
{
    ctx_t ctx = {
        .is_debug = 0,
        .is_error = 0,
        .error = NULL,
    };

    ctx.is_debug = is_debug();
    debug_println(&ctx, "debug flag set, running injection");
    if (!is_enabled())
    {
        debug_println(&ctx, "disabled flag set, not injecting");
        return;
    }

    // If we have to re-execute with execv, then we set this variable
    // to the pid of the current process. Check here to avoid recursion
    char pid[20];
    sprintf(pid, "%d", getpid());
    const char *force_exec_env = getenv("DD_INTERNAL_FORCE_EXEC");

    if (force_exec_env != NULL && strcmp(force_exec_env, pid) == 0)
    {
        debug_println(&ctx, "re-execution of library, not re-injecting");
        return;
    }

    char processing_out_buf[PROCESSING_OUT_BUF_SIZE] = {0};
    buf_t processing_out = {
        .data = processing_out_buf,
        .len = PROCESSING_OUT_BUF_SIZE,
    };

    spawn_with_stdout(&ctx, &processing_out);
    if (ctx.is_error)
    {
        debug_println(&ctx, "error while running inject process");
        debug_println(&ctx, "%s", ctx.error ? ctx.error : "error is missing");
        return;
    }

    int need_execv = parse_and_set_envs(&ctx, processing_out);

    if (need_execv == 1)
    {
        execv_self(&ctx, pid);
    }

    if (ctx.is_error)
    {
        debug_println(&ctx, "error while setting envs");
        debug_println(&ctx, "%s", ctx.error ? ctx.error : "error is missing");
    }
}
