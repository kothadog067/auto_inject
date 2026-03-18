#define _GNU_SOURCE
#define RUNNING_TESTS

#include <dd/configuration.h>
#include <dd/log.h>
#include "../configuration.h"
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
  char *tmp_path = malloc(strlen(TESTS_TEMP_DIR) + strlen(path) + 2);
  sprintf(tmp_path, "%s/%s", TESTS_TEMP_DIR, path);
  FILE *f = fopen(tmp_path, "rb");
  free(tmp_path);
  if (!f)
    return NULL;

  fseek(f, 0, SEEK_END);
  long size = ftell(f);
  rewind(f);

  char *buf = malloc((size_t)(size + 1));
  fread(buf, 1, (size_t)size, f);
  buf[size] = '\0';

  fclose(f);
  return buf;
}

#define REDIRECT_STDIO_TO(path, stream, orig_fd)                                                   \
  do {                                                                                             \
    orig_fd = dup(fileno(stream));                                                                 \
    char *tmp_path = malloc(strlen(TESTS_TEMP_DIR) + strlen(path) + 2);                            \
    sprintf(tmp_path, "%s/%s", TESTS_TEMP_DIR, path);                                              \
    freopen(tmp_path, "w", stream);                                                                \
    free(tmp_path);               \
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

// ----------------------------
// openlock mock
// ----------------------------

static char last_openlog_ident[1024] = {0};
static int last_openlog_option = -1;
static int last_openlog_facility = -1;
void openlog(const char *ident, int option, int facility) {
  strncpy(last_openlog_ident, ident, sizeof(last_openlog_ident) - 1);
  last_openlog_ident[sizeof(last_openlog_ident) - 1] = '\0';
  last_openlog_option = option;
  last_openlog_facility = facility;
}

void set_config(log_level level, log_sink sinks) {
  setenv(LOG_LEVEL_ENV, log_level_to_string(level), 1);
  SET_SINK(sinks);
  config_init();
}

// ----------------------------
// Test fixtures
//
struct logging {
  char c;
};

UTEST_F_SETUP(logging) {
  SUPRESS_UNUSED_WARNING();
  platform_init(NULL);
}

UTEST_F_TEARDOWN(logging) {
  SUPRESS_UNUSED_WARNING();
  unsetenv(LOG_LEVEL_ENV);
  unsetenv(LOG_SINKS_ENV);
  unsetenv(IS_DEBUG_ENV);
  unsetenv(LOG_SINK_PATH_ENV);
  log_shutdown();
}

// ----------------------------
// Tests
// ----------------------------

UTEST_F(logging, writes_to_stdout) {
  SUPRESS_UNUSED_WARNING();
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

UTEST_F(logging, writes_to_stderr) {
  SUPRESS_UNUSED_WARNING();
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

UTEST_F(logging, respects_log_level) {
  SUPRESS_UNUSED_WARNING();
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

UTEST_F(logging, sends_to_syslog) {
  SUPRESS_UNUSED_WARNING();
  set_config(LOG_INFO, LOG_SINK_SYSLOG);

  DD_LOG_INFO("disk usage at %d%%", 95);

  ASSERT_EQ(last_syslog_priority, (int)LOG_INFO);
  ASSERT_TRUE(strstr(last_syslog_buf, "disk usage at 95%") != NULL);
}

UTEST_F(logging, compatability_path_sink_envar) {
  SUPRESS_UNUSED_WARNING();
  setenv(LOG_SINK_PATH_ENV, "syslog", 1);
  setenv(LOG_LEVEL_ENV, log_level_to_string(LOG_DEBUG), 1);
  config_init();
  log_init();
  ASSERT_STREQ(config_log_syslog_ident(), last_openlog_ident);
  ASSERT_EQ(last_openlog_option, 1);
  ASSERT_EQ(last_openlog_facility, LOG_SINK_SYSLOG);
  DD_LOG_DEBUG("disk usage at %d%%", 95);
  ASSERT_EQ(last_syslog_priority, (int)LOG_DEBUG);
  ASSERT_TRUE(strstr(last_syslog_buf, "disk usage at 95%") != NULL);
}

UTEST_F(logging, sinks_from_string) {
  SUPRESS_UNUSED_WARNING();
  log_sink s;

  s = log_sink_from_string("stdout");
  ASSERT_EQ(LOG_SINK_STDOUT, (int)s);

  s = log_sink_from_string("stdoutgarbage");
  ASSERT_EQ(LOG_SINK_TYPE_UNKNOWN, (int)s);  // <- It thinks this should be LOG_SINK_STDOUT

  s = log_sink_from_string("/var/log/datadog/injection.log");
  ASSERT_EQ(LOG_SINK_FILE, (int)s);

  s = log_sink_from_string("/tmp/test.log");
  ASSERT_EQ(LOG_SINK_FILE, (int)s);

  // relative paths are not recognized as file sinks
  s = log_sink_from_string("relative/path.log");
  ASSERT_EQ(LOG_SINK_TYPE_UNKNOWN, (int)s);
}

UTEST_F(logging, log_levels_from_string) {
  SUPRESS_UNUSED_WARNING();
  log_level l;

  l = log_level_from_string("ERROR");
  ASSERT_EQ(LOG_ERR, (int)l);

  // verify case insensitivity (once)
  l = log_level_from_string("errOR");
  ASSERT_EQ(LOG_ERR, (int)l);

  l = log_level_from_string("INFO");
  ASSERT_EQ(LOG_INFO, (int)l);

  l = log_level_from_string("WARNING");
  ASSERT_EQ(LOG_WARNING, (int)l);

  l = log_level_from_string("WARN");
  ASSERT_EQ(LOG_WARNING, (int)l);

  l = log_level_from_string("CRITICAL");
  ASSERT_EQ(LOG_CRIT, (int)l);

  l = log_level_from_string("DEBUG");
  ASSERT_EQ(LOG_DEBUG, (int)l);

  l = log_level_from_string("TRACE");
  ASSERT_EQ(LOG_DEBUG, (int)l);

  l = log_level_from_string("OFF");
  ASSERT_EQ(LOG_NONE, (int)l);

  l = log_level_from_string("sadfasdfasd");
  ASSERT_EQ(LOG_NONE, (int)l);
}

UTEST_F(logging, writes_to_file_via_output_paths_envar) {
  SUPRESS_UNUSED_WARNING();
  const char *temp_path = TESTS_TEMP_DIR "/file_sink_test.log";

  // Remove any leftover file from a previous run
  unlink(temp_path);

  // Configure via DD_APM_INSTRUMENTATION_OUTPUT_PATHS
  setenv(LOG_SINK_PATH_ENV, temp_path, 1);
  setenv(LOG_LEVEL_ENV, log_level_to_string(LOG_DEBUG), 1);
  config_init();
  log_init();

  ASSERT_EQ((int)(config_log_sinks() & LOG_SINK_FILE), (int)LOG_SINK_FILE);
  ASSERT_STREQ(config_log_file_path(), temp_path);
  ASSERT_TRUE(config_log_file_stream() != NULL);

  DD_LOG_DEBUG("file sink test message %d", 42);

  // Flush so the data is on disk
  fflush(config_log_file_stream());

  FILE *f = fopen(temp_path, "r");
  ASSERT_TRUE(f != NULL);
  char buf[2048] = {0};
  fread(buf, 1, sizeof(buf) - 1, f);
  fclose(f);

  ASSERT_TRUE(strstr(buf, "file sink test message 42") != NULL);

  unlink(temp_path);
}

UTEST_F(logging, file_sink_fopen_failure) {
  SUPRESS_UNUSED_WARNING();

  // Point to a path inside a nonexistent directory so fopen will fail
  const char *bad_path = "/nonexistent_dir/impossible.log";
  setenv(LOG_SINK_PATH_ENV, bad_path, 1);
  setenv(LOG_LEVEL_ENV, log_level_to_string(LOG_WARNING), 1);
  config_init();
  log_init();

  ASSERT_EQ((int)(config_log_sinks() & LOG_SINK_FILE), (int)LOG_SINK_FILE);
  ASSERT_STREQ(config_log_file_path(), bad_path);
  ASSERT_TRUE(config_log_file_stream() == NULL);
}

UTEST_F(logging, file_sink_config_stores_path) {
  SUPRESS_UNUSED_WARNING();
  setenv(LOG_SINK_PATH_ENV, "/tmp/test_injection.log", 1);
  setenv(LOG_LEVEL_ENV, log_level_to_string(LOG_DEBUG), 1);
  config_init();

  ASSERT_EQ((int)(config_log_sinks() & LOG_SINK_FILE), (int)LOG_SINK_FILE);
  ASSERT_STREQ(config_log_file_path(), "/tmp/test_injection.log");
}

UTEST_F(logging, is_number) {
  SUPRESS_UNUSED_WARNING();
  ASSERT_TRUE(string_represents_number("1"));
  ASSERT_TRUE(string_represents_number("1234"));
  ASSERT_FALSE(string_represents_number("a"));
  ASSERT_FALSE(string_represents_number("abcd"));
  ASSERT_FALSE(string_represents_number("a123"));
  ASSERT_FALSE(string_represents_number("123a"));
  ASSERT_FALSE(string_represents_number(NULL));
  ASSERT_FALSE(string_represents_number(""));
}
