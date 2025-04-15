#define _GNU_SOURCE

#include <dd/config.h>
#include <dd/log.h>
#include "test.h"
#include "utils.h"

#include <fcntl.h>
#include <stdarg.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <syslog.h>
#include <unistd.h>
// ----------------------------
// Helpers for stdio capture
// ----------------------------

char *read_file_to_string(const char *path) {
  FILE *f = fopen(path, "rb");
  if (!f)
    return NULL;

  fseek(f, 0, SEEK_END);
  long size = ftell(f);
  rewind(f);

  char *buf = malloc(size + 1);
  fread(buf, 1, size, f);
  buf[size] = '\0';

  fclose(f);
  return buf;
}

#define REDIRECT_STDIO_TO(path, stream, orig_fd)                                                   \
  do {                                                                                             \
    orig_fd = dup(fileno(stream));                                                                 \
    freopen(path, "w", stream);                                                                    \
  } while (0)

#define RESTORE_STDIO_FROM(orig_fd, stream)                                                        \
  do {                                                                                             \
    fflush(stream);                                                                                \
    dup2(orig_fd, fileno(stream));                                                                 \
    close(orig_fd);                                                                                \
  } while (0)

// ----------------------------
// Syslog mock
// ----------------------------

static char last_syslog_buf[1024] = {0};
static int last_syslog_priority = -1;

void syslog(int priority, const char *fmt, ...) __attribute__((format(gnu_printf, 2, 3)));
void syslog(int priority, const char *fmt, ...) {
  va_list args;
  va_start(args, fmt);
  vsnprintf(last_syslog_buf, sizeof(last_syslog_buf), fmt, args);
  va_end(args);
  last_syslog_priority = priority;
}

void set_config(log_level_t level, log_sink_t sinks) {
  SET_log_level_t(level);
  SET_SINK(sinks);
  config_init();
}

// ----------------------------
// Tests
// ----------------------------

UTEST(logging, writes_to_stdout) {
  set_config(LOG_INFO, LOG_SINK_STDOUT);

  const char *temp_path = "stdout_capture.txt";
  int orig_stdout;
  REDIRECT_STDIO_TO(temp_path, stdout, orig_stdout);

  DD_LOG_INFO("hello %s", "world");

  RESTORE_STDIO_FROM(orig_stdout, stdout);

  char *output = read_file_to_string(temp_path);
  printf("output: %s\n", output);
  ASSERT_TRUE(output != NULL);
  ASSERT_TRUE(strstr(output, "hello world") != NULL);
  free(output);
}

UTEST(logging, writes_to_stderr) {
  set_config(LOG_ERR, LOG_SINK_STDERR);

  const char *temp_path = "stderr_capture.txt";
  int orig_stderr;
  REDIRECT_STDIO_TO(temp_path, stderr, orig_stderr);

  DD_LOG_ERROR("disk failure");

  RESTORE_STDIO_FROM(orig_stderr, stderr);

  char *output = read_file_to_string(temp_path);
  ASSERT_FALSE(output == NULL);
  ASSERT_TRUE(strstr(output, "disk failure") != NULL);
  free(output);
}

UTEST(logging, respects_log_level) {
  set_config(LOG_WARNING, LOG_SINK_STDOUT);

  const char *temp_path = "log_level.txt";
  int orig_stdout;
  REDIRECT_STDIO_TO(temp_path, stdout, orig_stdout);

  DD_LOG_DEBUG("this should NOT appear");

  RESTORE_STDIO_FROM(orig_stdout, stdout);

  char *output = read_file_to_string(temp_path);
  ASSERT_FALSE(output == NULL);
  ASSERT_EQ(strlen(output), (size_t)0);  // Nothing should be printed
  free(output);
}

UTEST(logging, sends_to_syslog) {
  set_config(LOG_INFO, LOG_SINK_SYSLOG);

  DD_LOG_INFO("disk usage at %d%%", 95);

  ASSERT_EQ(last_syslog_priority, (int)LOG_INFO);
  ASSERT_TRUE(strstr(last_syslog_buf, "disk usage at 95%") != NULL);
}
