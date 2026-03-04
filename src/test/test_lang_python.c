#define _GNU_SOURCE

#include <dd/arena.h>
#include <dd/envs_injector.h>
#include <dd/languages.h>
#include <dd/platform.h>
#include <dd/process.h>

#include "../lang/python/python.h"

#include "test.h"
#include "utils.h"

env_t *python_inject_envs(arena_t *arena, const char *package_path);
bool python_inject_ignore(const semver_t *semver);

struct lang_python {
  char c;
};

UTEST_F_SETUP(lang_python) {
  SUPRESS_UNUSED_WARNING();
  platform_init(NULL);
  process_init();
  
  // Reset process_args before process_init() so update_policies() does not use argv from a previous test
  static args_t process_args = {.argc = 0, .argv = NULL, .status = PROCESS_ARGS_UNINITIALIZED};
  set_process_args(process_args);
  process_init();
  set_language(&python_operations);
}

UTEST_F_TEARDOWN(lang_python) {
  SUPRESS_UNUSED_WARNING();
  set_language(NULL);
  unsetenv("PYTHONPATH");
  // Reset process_args so the next test does not use argv pointers that pointed into this test's stack
  set_process_args((args_t){.argc = 0, .argv = NULL, .status = PROCESS_ARGS_UNINITIALIZED});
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
       {{"PYTHONPATH", "/python/path:/bim/baz:/foo/bar"}}},
      {"/foo/bar/python/path:/bim/baz",
       "/foo/bar",
       1,
       {{"PYTHONPATH", "/foo/bar/python/path:/bim/baz:/foo/bar"}}},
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
      ASSERT_STREQ(tests[i].envs_expected[j].name, envs->name);
      ASSERT_STREQ(tests[i].envs_expected[j].value, envs->value);
      envs = envs->next;
    }
  }
}

UTEST_F(lang_python, ignore) {
  SUPRESS_UNUSED_WARNING();

  args_t args = {.argc = 2, .argv = (char *[]){(char *)"foo", (char *)"bar", NULL}};
  set_process_args(args);

  static const version_tuple_t python_version_2_8_0 = GEN_SEMVER_VERSION_VAR(2, 8, 0);
  set_language(&python_operations);
  ASSERT_TRUE(python_inject_ignore(&python_version_2_8_0.semver));

  static const version_tuple_t python_version_3_6_8 = GEN_SEMVER_VERSION_VAR(3, 6, 8);
  set_language(&python_operations);
  ASSERT_TRUE(python_inject_ignore(&python_version_3_6_8.semver));

  static const version_tuple_t python_version_3_7_0 = GEN_SEMVER_VERSION_VAR(3, 7, 0);
  set_language(&python_operations);
  ASSERT_FALSE(python_inject_ignore(&python_version_3_7_0.semver));

  args = (args_t){.argc = 2, .argv = (char *[]){(char *)"python", (char *)"AnsiballZ.py", NULL}};
  set_process_args(args);
  ASSERT_TRUE(python_inject_ignore(&python_version_3_7_0.semver));

  args = (args_t){.argc = 2, .argv = (char *[]){(char *)"python", (char *)"DragonballZ.py", NULL}};
  set_process_args(args);
  ASSERT_FALSE(python_inject_ignore(&python_version_3_7_0.semver));
}
