#define _GNU_SOURCE

#include <dd/process.h>
#include "../linux/apps/nginx/nginx_args.h"

#include "test.h"
#include "utils.h"

struct nginx_g_flag {
  char c;
};

UTEST_F_SETUP(nginx_g_flag) {
  SUPRESS_UNUSED_WARNING();
}

UTEST_F_TEARDOWN(nginx_g_flag) {
  SUPRESS_UNUSED_WARNING();
}


UTEST_F(nginx_g_flag, no_g_flag_adds_it) {
  SUPRESS_UNUSED_WARNING();

  const char *argv[] = {"nginx", "-c", "/etc/nginx/nginx.conf"};
  args_t args = {.argc = 3, .argv = (char **)argv};
  const char *module = "/path/to/module.so";

  args_t *new_args = nginx_build_args_with_module(&args, module);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(5, new_args->argc);
  ASSERT_STREQ("nginx", new_args->argv[0]);
  ASSERT_STREQ("-c", new_args->argv[1]);
  ASSERT_STREQ("/etc/nginx/nginx.conf", new_args->argv[2]);
  ASSERT_STREQ("-g", new_args->argv[3]);
  ASSERT_STREQ(
    "load_module /path/to/module.so;",
    new_args->argv[4]
  );
  ASSERT_EQ(NULL, new_args->argv[5]);

  nginx_free_args(new_args);
}

UTEST_F(nginx_g_flag, existing_g_flag_prepends) {
  SUPRESS_UNUSED_WARNING();

  const char *argv[] = {"nginx", "-g", "daemon off;"};
  args_t args = {.argc = 3, .argv = (char **)argv};
  const char *module = "/path/to/module.so";

  args_t *new_args = nginx_build_args_with_module(&args, module);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(3, new_args->argc);
  ASSERT_STREQ("nginx", new_args->argv[0]);
  ASSERT_STREQ("-g", new_args->argv[1]);
  ASSERT_STREQ(
    "load_module /path/to/module.so; "
    "daemon off;",
    new_args->argv[2]
  );
  ASSERT_EQ(NULL, new_args->argv[3]);

  nginx_free_args(new_args);
}

UTEST_F(nginx_g_flag, multiple_existing_directives) {
  SUPRESS_UNUSED_WARNING();

  const char *argv[] = {"nginx", "-c", "/etc/nginx/nginx.conf", "-g", "daemon off; worker_processes 4;"};
  args_t args = {.argc = 5, .argv = (char **)argv};
  const char *module = "/path/to/module.so";

  args_t *new_args = nginx_build_args_with_module(&args, module);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(5, new_args->argc);
  ASSERT_STREQ("nginx", new_args->argv[0]);
  ASSERT_STREQ("-c", new_args->argv[1]);
  ASSERT_STREQ("/etc/nginx/nginx.conf", new_args->argv[2]);
  ASSERT_STREQ("-g", new_args->argv[3]);
  ASSERT_STREQ(
    "load_module /path/to/module.so; "
    "daemon off; "
    "worker_processes 4;",
    new_args->argv[4]
  );
  ASSERT_EQ(NULL, new_args->argv[5]);

  nginx_free_args(new_args);
}

UTEST_F(nginx_g_flag, existing_without_semicolon) {
  SUPRESS_UNUSED_WARNING();

  const char *argv[] = {"nginx", "-g", "load_module some_random_module.so"};
  args_t args = {.argc = 3, .argv = (char **)argv};
  const char *module = "/path/to/module.so";

  args_t *new_args = nginx_build_args_with_module(&args, module);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(3, new_args->argc);
  ASSERT_STREQ("nginx", new_args->argv[0]);
  ASSERT_STREQ("-g", new_args->argv[1]);
  ASSERT_STREQ(
    "load_module /path/to/module.so; "
    "load_module some_random_module.so",
    new_args->argv[2]
  );
  ASSERT_EQ(NULL, new_args->argv[3]);

  nginx_free_args(new_args);
}

UTEST_F(nginx_g_flag, multiple_g_flags_uses_last) {
  SUPRESS_UNUSED_WARNING();

  const char *argv[] = {"nginx", "-g", "daemon off;", "-g", "worker_processes 2;"};
  args_t args = {.argc = 5, .argv = (char **)argv};
  const char *module = "/path/to/module.so";

  args_t *new_args = nginx_build_args_with_module(&args, module);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(5, new_args->argc);
  ASSERT_STREQ("nginx", new_args->argv[0]);
  ASSERT_STREQ("-g", new_args->argv[1]);
  // First -g flag should be passed as-is
  ASSERT_STREQ("daemon off;", new_args->argv[2]);
  ASSERT_STREQ("-g", new_args->argv[3]);
  // Only modify the last -g flag
  ASSERT_STREQ(
    "load_module /path/to/module.so; "
    "worker_processes 2;",
    new_args->argv[4]
  );
  ASSERT_EQ(NULL, new_args->argv[5]);

  nginx_free_args(new_args);
}

UTEST_F(nginx_g_flag, multiple_g_flags_with_other_args_uses_last) {
  SUPRESS_UNUSED_WARNING();

  const char *argv[] = {"nginx", "-c", "/etc/nginx/nginx.conf", "-g", "daemon off;", "-p", "/var/run", "-g", "worker_processes 4;"};
  args_t args = {.argc = 9, .argv = (char **)argv};
  const char *module = "/path/to/module.so";

  args_t *new_args = nginx_build_args_with_module(&args, module);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(9, new_args->argc);
  ASSERT_STREQ("nginx", new_args->argv[0]);
  ASSERT_STREQ("-c", new_args->argv[1]);
  ASSERT_STREQ("/etc/nginx/nginx.conf", new_args->argv[2]);
  ASSERT_STREQ("-g", new_args->argv[3]);
  // First -g flag should be passed as-is
  ASSERT_STREQ("daemon off;", new_args->argv[4]);
  ASSERT_STREQ("-p", new_args->argv[5]);
  ASSERT_STREQ("/var/run", new_args->argv[6]);
  ASSERT_STREQ("-g", new_args->argv[7]);
  // Only modify the last -g flag
  ASSERT_STREQ(
    "load_module /path/to/module.so; "
    "worker_processes 4;",
    new_args->argv[8]
  );
  ASSERT_EQ(NULL, new_args->argv[9]);

  nginx_free_args(new_args);
}

UTEST_F(nginx_g_flag, three_g_flags_uses_last) {
  SUPRESS_UNUSED_WARNING();

  const char *argv[] = {"nginx", "-g", "daemon on;", "-g", "daemon off;", "-g", "worker_processes 8;"};
  args_t args = {.argc = 7, .argv = (char **)argv};
  const char *module = "/path/to/module.so";

  args_t *new_args = nginx_build_args_with_module(&args, module);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(7, new_args->argc);
  ASSERT_STREQ("nginx", new_args->argv[0]);
  ASSERT_STREQ("-g", new_args->argv[1]);
  // First -g flag should be passed as-is
  ASSERT_STREQ("daemon on;", new_args->argv[2]);
  ASSERT_STREQ("-g", new_args->argv[3]);
  // Second -g flag should be passed as-is
  ASSERT_STREQ("daemon off;", new_args->argv[4]);
  ASSERT_STREQ("-g", new_args->argv[5]);
  // Only modify the last -g flag (third one)
  ASSERT_STREQ(
    "load_module /path/to/module.so; "
    "worker_processes 8;",
    new_args->argv[6]
  );
  ASSERT_EQ(NULL, new_args->argv[7]);

  nginx_free_args(new_args);
}

UTEST_F(nginx_g_flag, argc_1_only_program_name) {
  SUPRESS_UNUSED_WARNING();

  // Edge case: only program name, no arguments
  const char *argv[] = {"nginx"};
  args_t args = {.argc = 1, .argv = (char **)argv};
  const char *module = "/path/to/module.so";

  args_t *new_args = nginx_build_args_with_module(&args, module);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(3, new_args->argc);
  ASSERT_STREQ("nginx", new_args->argv[0]);
  ASSERT_STREQ("-g", new_args->argv[1]);
  ASSERT_STREQ("load_module /path/to/module.so;", new_args->argv[2]);
  ASSERT_EQ(NULL, new_args->argv[3]);

  nginx_free_args(new_args);
}

UTEST_F(nginx_g_flag, argc_2_single_arg) {
  SUPRESS_UNUSED_WARNING();

  // Edge case: program name + single arg (no valid -g pair possible)
  const char *argv[] = {"nginx", "-c"};
  args_t args = {.argc = 2, .argv = (char **)argv};
  const char *module = "/path/to/module.so";

  args_t *new_args = nginx_build_args_with_module(&args, module);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(4, new_args->argc);
  ASSERT_STREQ("nginx", new_args->argv[0]);
  ASSERT_STREQ("-c", new_args->argv[1]);
  ASSERT_STREQ("-g", new_args->argv[2]);
  ASSERT_STREQ("load_module /path/to/module.so;", new_args->argv[3]);
  ASSERT_EQ(NULL, new_args->argv[4]);

  nginx_free_args(new_args);
}

UTEST_F(nginx_g_flag, trailing_g_flag_no_value) {
  SUPRESS_UNUSED_WARNING();

  // Edge case: -g at the end with no value after it
  // The loop starts at i = argc - 2 = 2, so -g at position 3 is never checked
  // This means a new -g flag gets added (doesn't find the malformed trailing one)
  const char *argv[] = {"nginx", "-c", "config", "-g"};
  args_t args = {.argc = 4, .argv = (char **)argv};
  const char *module = "/path/to/module.so";

  args_t *new_args = nginx_build_args_with_module(&args, module);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(6, new_args->argc);
  ASSERT_STREQ("nginx", new_args->argv[0]);
  ASSERT_STREQ("-c", new_args->argv[1]);
  ASSERT_STREQ("config", new_args->argv[2]);
  ASSERT_STREQ("-g", new_args->argv[3]);  // Original trailing -g (no value)
  ASSERT_STREQ("-g", new_args->argv[4]);  // New -g added
  ASSERT_STREQ("load_module /path/to/module.so;", new_args->argv[5]);
  ASSERT_EQ(NULL, new_args->argv[6]);

  nginx_free_args(new_args);
}

