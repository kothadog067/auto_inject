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

static void free_new_args(char **new_args, int argc, args_t *original_args) {
  for (int i = 0; i < argc; ++i) {
    if (new_args[i]) {
      bool is_original = false;
      for (int j = 0; j < original_args->argc; ++j) {
        if (new_args[i] == original_args->argv[j]) {
          is_original = true;
          break;
        }
      }
      if (!is_original && strcmp(new_args[i], "-g") != 0) {
        free(new_args[i]);
      }
    }
  }
  free(new_args);
}

UTEST_F(nginx_g_flag, no_g_flag_adds_it) {
  SUPRESS_UNUSED_WARNING();

  const char *argv[] = {"nginx", "-c", "/etc/nginx/nginx.conf"};
  args_t args = {.argc = 3, .argv = (char **)argv};
  const char *module = "/path/to/module.so";
  int new_argc = 0;

  char **new_args = nginx_build_args_with_module(&args, module, &new_argc);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(5, new_argc);
  ASSERT_STREQ("nginx", new_args[0]);
  ASSERT_STREQ("-c", new_args[1]);
  ASSERT_STREQ("/etc/nginx/nginx.conf", new_args[2]);
  ASSERT_STREQ("-g", new_args[3]);
  ASSERT_STREQ(
    "load_module /path/to/module.so;",
    new_args[4]
  );
  ASSERT_EQ(NULL, new_args[5]);

  free_new_args(new_args, new_argc, &args);
}

UTEST_F(nginx_g_flag, existing_g_flag_prepends) {
  SUPRESS_UNUSED_WARNING();

  const char *argv[] = {"nginx", "-g", "daemon off;"};
  args_t args = {.argc = 3, .argv = (char **)argv};
  const char *module = "/path/to/module.so";
  int new_argc = 0;

  char **new_args = nginx_build_args_with_module(&args, module, &new_argc);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(3, new_argc);
  ASSERT_STREQ("nginx", new_args[0]);
  ASSERT_STREQ("-g", new_args[1]);
  ASSERT_STREQ(
    "load_module /path/to/module.so; "
    "daemon off;",
    new_args[2]
  );
  ASSERT_EQ(NULL, new_args[3]);

  free_new_args(new_args, new_argc, &args);
}

UTEST_F(nginx_g_flag, multiple_existing_directives) {
  SUPRESS_UNUSED_WARNING();

  const char *argv[] = {"nginx", "-c", "/etc/nginx/nginx.conf", "-g", "daemon off; worker_processes 4;"};
  args_t args = {.argc = 5, .argv = (char **)argv};
  const char *module = "/path/to/module.so";
  int new_argc = 0;

  char **new_args = nginx_build_args_with_module(&args, module, &new_argc);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(5, new_argc);
  ASSERT_STREQ("nginx", new_args[0]);
  ASSERT_STREQ("-c", new_args[1]);
  ASSERT_STREQ("/etc/nginx/nginx.conf", new_args[2]);
  ASSERT_STREQ("-g", new_args[3]);
  ASSERT_STREQ(
    "load_module /path/to/module.so; "
    "daemon off; "
    "worker_processes 4;",
    new_args[4]
  );
  ASSERT_EQ(NULL, new_args[5]);

  free_new_args(new_args, new_argc, &args);
}

UTEST_F(nginx_g_flag, existing_without_semicolon) {
  SUPRESS_UNUSED_WARNING();

  const char *argv[] = {"nginx", "-g", "load_module some_random_module.so"};
  args_t args = {.argc = 3, .argv = (char **)argv};
  const char *module = "/path/to/module.so";
  int new_argc = 0;

  char **new_args = nginx_build_args_with_module(&args, module, &new_argc);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(3, new_argc);
  ASSERT_STREQ("nginx", new_args[0]);
  ASSERT_STREQ("-g", new_args[1]);
  ASSERT_STREQ(
    "load_module /path/to/module.so; "
    "load_module some_random_module.so",
    new_args[2]
  );
  ASSERT_EQ(NULL, new_args[3]);

  free_new_args(new_args, new_argc, &args);
}

UTEST_F(nginx_g_flag, multiple_g_flags_uses_last) {
  SUPRESS_UNUSED_WARNING();

  const char *argv[] = {"nginx", "-g", "daemon off;", "-g", "worker_processes 2;"};
  args_t args = {.argc = 5, .argv = (char **)argv};
  const char *module = "/path/to/module.so";
  int new_argc = 0;

  char **new_args = nginx_build_args_with_module(&args, module, &new_argc);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(5, new_argc);
  ASSERT_STREQ("nginx", new_args[0]);
  ASSERT_STREQ("-g", new_args[1]);
  // First -g flag should be passed as-is
  ASSERT_STREQ("daemon off;", new_args[2]);
  ASSERT_STREQ("-g", new_args[3]);
  // Only modify the last -g flag
  ASSERT_STREQ(
    "load_module /path/to/module.so; "
    "worker_processes 2;",
    new_args[4]
  );
  ASSERT_EQ(NULL, new_args[5]);

  free_new_args(new_args, new_argc, &args);
}

UTEST_F(nginx_g_flag, multiple_g_flags_with_other_args_uses_last) {
  SUPRESS_UNUSED_WARNING();

  const char *argv[] = {"nginx", "-c", "/etc/nginx/nginx.conf", "-g", "daemon off;", "-p", "/var/run", "-g", "worker_processes 4;"};
  args_t args = {.argc = 9, .argv = (char **)argv};
  const char *module = "/path/to/module.so";
  int new_argc = 0;

  char **new_args = nginx_build_args_with_module(&args, module, &new_argc);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(9, new_argc);
  ASSERT_STREQ("nginx", new_args[0]);
  ASSERT_STREQ("-c", new_args[1]);
  ASSERT_STREQ("/etc/nginx/nginx.conf", new_args[2]);
  ASSERT_STREQ("-g", new_args[3]);
  // First -g flag should be passed as-is
  ASSERT_STREQ("daemon off;", new_args[4]);
  ASSERT_STREQ("-p", new_args[5]);
  ASSERT_STREQ("/var/run", new_args[6]);
  ASSERT_STREQ("-g", new_args[7]);
  // Only modify the last -g flag
  ASSERT_STREQ(
    "load_module /path/to/module.so; "
    "worker_processes 4;",
    new_args[8]
  );
  ASSERT_EQ(NULL, new_args[9]);

  free_new_args(new_args, new_argc, &args);
}

UTEST_F(nginx_g_flag, three_g_flags_uses_last) {
  SUPRESS_UNUSED_WARNING();

  const char *argv[] = {"nginx", "-g", "daemon on;", "-g", "daemon off;", "-g", "worker_processes 8;"};
  args_t args = {.argc = 7, .argv = (char **)argv};
  const char *module = "/path/to/module.so";
  int new_argc = 0;

  char **new_args = nginx_build_args_with_module(&args, module, &new_argc);

  ASSERT_NE(NULL, new_args);
  ASSERT_EQ(7, new_argc);
  ASSERT_STREQ("nginx", new_args[0]);
  ASSERT_STREQ("-g", new_args[1]);
  // First -g flag should be passed as-is
  ASSERT_STREQ("daemon on;", new_args[2]);
  ASSERT_STREQ("-g", new_args[3]);
  // Second -g flag should be passed as-is
  ASSERT_STREQ("daemon off;", new_args[4]);
  ASSERT_STREQ("-g", new_args[5]);
  // Only modify the last -g flag (third one)
  ASSERT_STREQ(
    "load_module /path/to/module.so; "
    "worker_processes 8;",
    new_args[6]
  );
  ASSERT_EQ(NULL, new_args[7]);

  free_new_args(new_args, new_argc, &args);
}

