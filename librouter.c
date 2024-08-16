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

static int debug_enabled = 0;

static void setup_debugging(void)
{
    const char *debug_env = getenv("DD_APM_INSTRUMENTATION_DEBUG");
    if (debug_env != NULL && strcmp(debug_env, "true") == 0)
    {
        debug_enabled = 1;
    }
}

static void debug_print(const char *message)
{
    if (debug_enabled && message != NULL)
    {
        fprintf(stderr, "%s", message);
    }
}

struct dd_preload_alarm_ctx
{
    struct sigaction old_sigaction;
    struct itimerval old_itimerval;
} typedef dd_preload_alarm_ctx_t;

int dd_preload_setup_alarm(dd_preload_alarm_ctx_t *alarm_ctx, int timeout_ms)
{
    int res = 0;
    struct sigaction new_action = {0};
    sigemptyset(&new_action.sa_mask);

    res = sigaction(SIGALRM, &new_action, &alarm_ctx->old_sigaction);
    if (res < 0)
    {
        return res;
    }
    struct itimerval itimerval = {0};
    itimerval.it_value.tv_sec = timeout_ms / 1000;
    itimerval.it_value.tv_usec = (timeout_ms % 1000) * 1000;

    return setitimer(ITIMER_REAL, &itimerval, &alarm_ctx->old_itimerval);
}

int dd_preload_disarm_alarm(dd_preload_alarm_ctx_t *alarm_ctx)
{
    int res = 0;

    // Restore previous signal handler
    res = sigaction(SIGALRM, &alarm_ctx->old_sigaction, NULL);
    if (res < 0)
    {
        // todo debug
        return res;
    }
    return 0;
}

void dd_preload_execve_process(char *file, char **args, char **envs, int stdout_pipes[2])
{
    int res = 0;

    int pipe_reader = stdout_pipes[0], pipe_writer = stdout_pipes[1];
    res = close(pipe_reader);
    if (res < 0)
    {
        // todo debug
        return;
    }

    res = dup2(pipe_writer, STDOUT_FILENO);
    if (res < 0)
    {
        // todo debug
        return;
    }
    res = execve(file, args, envs);
    if (res < 0)
    {
        // todo debug
        return;
    }
    // todo we shouldn't here
}

typedef struct dd_preload_buf_t
{
    char *buf;
    ssize_t buf_len;
} dd_preload_buf_t;

// dd_preload_read_to_end reads from the buffer and returns a variable size buffer.
// It reads until it reaches EOF, or the first error and returns what it has read until then.
// The buffer capacity is doubled everytime length reaches capacity.
//
// In particular, it is interrupted by EINTR.
dd_preload_buf_t dd_preload_read_to_end(int reader_fd)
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
        .buf = buf,
        .buf_len = buf_len,
    };
}

dd_preload_buf_t dd_preload_spawn_with_stdout(char *file, char **args, char **envs)
{
    int res = 0;
    int pipes[2] = {0};
    res = pipe(pipes);
    if (res < 0)
    {
        return (dd_preload_buf_t){
            .buf = NULL,
            .buf_len = -1,
        };
    }

    pid_t fork_pid = fork();
    if (fork_pid < 0)
    {
        return (dd_preload_buf_t){
            .buf = NULL,
            .buf_len = -1,
        };
    }
    if (fork_pid == 0)
    {
        // We are the fork
        dd_preload_execve_process(file, args, envs, pipes);
        // If we reach there we failed the execve.
        exit(1);
    }

    int pipe_reader = pipes[0], pipe_writer = pipes[1];
    res = close(pipe_reader);
    if (res < 0)
    {
        // todo debug
        return (dd_preload_buf_t){
            .buf = NULL,
            .buf_len = -1,
        };
    }

    dd_preload_alarm_ctx_t alarm_ctx = {0};
    res = dd_preload_setup_alarm(&alarm_ctx, 1000);
    if (res < 0)
    {
        // todo debug
        return (dd_preload_buf_t){
            .buf = NULL,
            .buf_len = -1,
        };
    }
    dd_preload_buf_t buf = dd_preload_read_to_end(pipe_writer);
    res = dd_preload_disarm_alarm(&alarm_ctx);
    if (res < 0)
    {
        // todo debug but we continue because what can we do
    }

    return buf;
}

// dd_preload_get_pid fetches the pid of the current process, and
// copies it inside out_pid_str. If out_pid_len is not big enough it
// returns an error.
//
// We parse the pid from /proc/self/stat , which should always be formatted as
// "%pid (%binary_name) <other things>"
// https://man7.org/linux/man-pages/man5/proc_pid_stat.5.html
int dd_preload_get_pid(char *out_pid_str, ssize_t out_pid_len)
{

    int stat_fd = open("/proc/self/stat", O_RDONLY);
    if (stat_fd < 0)
    {
        return -1;
    }

    char stat_buffer[512] = {0};
    ssize_t stat_buffer_read = read(stat_fd, stat_buffer, sizeof(stat_buffer) - 1);
    if (stat_buffer_read < 0)
    {
        return -1;
    }

    for (int i = 0; i < stat_buffer_read; i++)
    {
        if (stat_buffer[i] == '\0' || stat_buffer[i] == ' ')
        {
            break;
        }
        if (stat_buffer[i] < '0' || '9' < stat_buffer[i])
        {
            return -1;
        }
        if (i >= out_pid_len)
        {
            return -1;
        }
        out_pid_str[i] = stat_buffer[i];
    }
    return 0;
}

#define INJECT_PROCESS_PATH ""

dd_preload_buf_t dd_preload_run_process(void)
{
    int res = -1;

    char pid_str[32] = {0};
    res = dd_preload_get_pid(pid_str, sizeof(pid_str) - 1);
    if (res < -1)
    {
        return (dd_preload_buf_t){
            .buf = NULL,
            .buf_len = -1,
        };
    }

    char **args = {
        pid_str,
        NULL,
    };
    char **envs = {
        NULL,
    };
    char *path = INJECT_PROCESS_PATH;
    return dd_preload_spawn_with_stdout(path, args, envs);
}

char dd_preload_get(dd_preload_buf_t buf, size_t idx)
{
    if (idx >= buf.buf_len)
    {
        // TODO return err
        return 0;
    }
    return buf.buf[idx];
}

char *dd_preload_slice(dd_preload_buf_t buf, size_t idx, size_t slice_len)
{
    if (idx + slice_len >= buf.buf_len)
    {
        // TODO return err
        return 0;
    }
    return &buf.buf[idx];
}

int dd_preload_decode_u16(dd_preload_buf_t buf, size_t offset, u_int16_t *out)
{
    char *len = dd_preload_slice(buf, offset, 2);
    *out = ((u_int16_t)(len[0]) << 8) + (u_int16_t)(len[1]);
    return offset + 2;
}

int dd_preload_decode_u32(dd_preload_buf_t buf, size_t offset, u_int32_t *out)
{
    char *len = dd_preload_slice(buf, offset, 4);
    *out = (u_int32_t)(len[0]) << 24 + (u_int32_t)(len[1]) << 16 + (u_int32_t)(len[2]) << 8 + (u_int32_t)(len[3]);
    return offset + 4;
}

size_t dd_preload_mp_read_array_length(dd_preload_buf_t buf, size_t offset, size_t *array_len)
{
    char type_marker = dd_preload_get(buf, offset);
    offset += 1;
    if (0x80 <= type_marker && type_marker <= 0x8f)
    {
        *array_len = type_marker & 0b1111;
    }
    else if (type_marker == 0xdc)
    {
        u_int16_t len = 0;
        offset = dd_preload_decode_u16(buf, offset, &len);
        *array_len = len;
    }
    else if (type_marker == 0xdd)
    {
        u_int32_t len = 0;
        offset = dd_preload_decode_u32(buf, offset, &len);
        *array_len = len;
    }
    else
    {
        // todo err
    }

    return offset;
}

size_t dd_preload_mp_read_str_len(dd_preload_buf_t buf, size_t offset, size_t *str_len)
{
    char type_marker = dd_preload_get(buf, offset);
    offset += 1;
    if (0x90 <= type_marker && type_marker <= 0x9f)
    {
        *str_len = type_marker & 0b1111;
    }
    else if (type_marker == 0xda)
    {
        u_int16_t len = 0;
        offset = dd_preload_decode_u16(buf, offset, &len);
        *str_len = len;
    }
    else if (type_marker == 0xdb)
    {
        u_int32_t len = 0;
        offset = dd_preload_decode_u32(buf, offset, &len);
        *str_len = len;
    }
    else
    {
        // todo err
    }
    return offset;
}

size_t dd_preload_mp_read_env_item(dd_preload_buf_t buf, size_t offset, char **out_key, char **out_value)
{
    char type_marker = dd_preload_get(buf, offset);
    offset += 1;
    // Check a map with two items
    if (type_marker >> 4 == 0b1000 && type_marker & 0b1111 == 2)
    {
        // todo err
    }
    for (int i = 0; i < 2; i++)
    {
        size_t key_len = 0;
        offset = dd_preload_mp_read_str_len(buf, offset, &key_len);
        if (key_len != 1)
        {
            // todo err
        }
        char key = dd_preload_get(buf, offset);
        offset += 1;

        size_t value_len = 0;
        offset = dd_preload_mp_read_str_len(buf, offset, &value_len);
        char *value = dd_preload_slice(buf, offset, key_len);
        offset += value_len;

        if (key == 'k')
        {
            *out_key = value;
        }
        else if (key == 'v')
        {
            *out_value = value;
        }
        else
        {
            // todo err
        }
    }
}

void dd_preload_set_envs(dd_preload_buf_t buf)
{
    size_t offset = 0;
    size_t array_len = 0;
    offset = dd_preload_mp_read_array_length(buf, offset, &array_len);
    // todo err
    for (size_t i = 0; i < array_len; i++)
    {
        char *env_key = NULL;
        char *env_value = NULL;
        offset = dd_preload_mp_read_env_item(buf, offset, &env_key, &env_value);
        // todo err

        if (env_key != NULL && env_value != NULL)
        {
            setenv(env_key, env_value, 1);
        }
    }
}

static void __attribute__((constructor)) init_datadog(void)
{
    setup_debugging();
    dd_preload_buf_t stdout = dd_preload_run_process();
    if (stdout.buf_len < 0)
    {
        // TODO print err
        return;
    }
    dd_preload_set_envs(stdout);
    free(stdout.buf);
}
