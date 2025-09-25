#define _GNU_SOURCE

#include <dd/arena.h>
#include <dd/envs_injector.h>
#include <dd/languages.h>
#include <dd/platform.h>
#include <dd/processes.h>

#include "../lang/python/python.h"

#include "test.h"
#include "utils.h"

env_t *python_inject_envs(arena_t *arena, const char *package_path);
bool python_inject_ignore();

struct lang_python {
  char c;
};

UTEST_F_SETUP(lang_python) {
  SUPRESS_UNUSED_WARNING();
  platform_init();
  process_init();
  set_language(&python_operations, "3.10");
}

UTEST_F_TEARDOWN(lang_python) {
  SUPRESS_UNUSED_WARNING();
  set_language(NULL, NULL);
  unsetenv("PYTHONPATH");
}

UTEST_F(lang_python, inject_envs) {
  SUPRESS_UNUSED_WARNING();

  struct {
    const char *orig_pythonpath;
    const char *package_path;
    size_t envs_expected_count;
    struct {
      const char *name;
      const char *value;
    } envs_expected[2];
  } tests[] = {
      {NULL, "/foo/bar", 1, {{"PYTHONPATH", "/foo/bar"}}},
      {"/python/path", "/foo/bar", 1, {{"PYTHONPATH", "/python/path:/foo/bar"}}},
      {"/python/path:/foo/bar:/bim/baz",
       "/foo/bar",
       1,
       {{"PYTHONPATH", "/python/path:/foo/bar:/bim/baz"}}},
      {"/foo/bar/python/path:/bim/baz",
       "/foo/bar",
       1,
       {{"PYTHONPATH", "/foo/bar/python/path:/bim/baz"}}},
  };
  for (size_t i = 0; i < sizeof(tests) / sizeof(tests[0]); i++) {
    if (tests[i].orig_pythonpath) {
      setenv("PYTHONPATH", tests[i].orig_pythonpath, 1);
    } else {
      unsetenv("PYTHONPATH");
    }

    uint8_t buffer[65536] = {0};
    arena_t arena = arena_new(buffer, sizeof(buffer));

    env_t *envs = python_inject_envs(&arena, tests[i].package_path);

    ASSERT_EQ(envs_count(envs), tests[i].envs_expected_count);
    for (size_t j = 0; j < tests[i].envs_expected_count; j++) {
      ASSERT_STREQ(envs->name, tests[i].envs_expected[j].name);
      ASSERT_STREQ(envs->value, tests[i].envs_expected[j].value);
      envs = envs->next;
    }
  }
}

UTEST_F(lang_python, ignore) {
  SUPRESS_UNUSED_WARNING();

  args_t args = {.argc = 2, .argv = (char *[]){(char *)"foo", (char *)"bar", NULL}};
  set_process_args(args);

  set_language(&python_operations, "2.8.0");
  ASSERT_TRUE(python_inject_ignore());

  set_language(&python_operations, "3.6.8");
  ASSERT_TRUE(python_inject_ignore());

  set_language(&python_operations, "3.7.0");
  ASSERT_FALSE(python_inject_ignore());

  args = (args_t){.argc = 2, .argv = (char *[]){(char *)"python", (char *)"AnsiballZ.py", NULL}};
  set_process_args(args);
  ASSERT_TRUE(python_inject_ignore());

  args = (args_t){.argc = 2, .argv = (char *[]){(char *)"python", (char *)"DragonballZ.py", NULL}};
  set_process_args(args);
  ASSERT_FALSE(python_inject_ignore());
}
