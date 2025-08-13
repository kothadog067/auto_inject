#define _GNU_SOURCE

#include <dd/arena.h>
#include <dd/envs_injector.h>
#include <dd/platform.h>

#include "../lang/php/php.h"

#include "test.h"
#include "utils.h"

env_t *php_inject_envs(arena_t *arena, const char *lang_version, const char *package_path);

struct lang_php {
  char c;
};

UTEST_F_SETUP(lang_php) {
  SUPRESS_UNUSED_WARNING();
  platform_init(0);
}

UTEST_F_TEARDOWN(lang_php) {
  SUPRESS_UNUSED_WARNING();
}

UTEST_F(lang_php, language_support_ok) {
  SUPRESS_UNUSED_WARNING();

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  env_t *envs = php_inject_envs(&arena, "8", "/foo/bar");

  ASSERT_EQ(envs_count(envs), (size_t)2);

  const char *expected_php_ini_scan_dir = NULL;
  if (platform_libc() == LIBC_GLIBC) {
    expected_php_ini_scan_dir = ":/foo/bar/linux-gnu/loader";
  } else {
    expected_php_ini_scan_dir = ":/foo/bar/linux-musl/loader";
  }

  struct {
    const char *name;
    const char *value;
  } envs_expected[] = {
      {"DD_LOADER_PACKAGE_PATH", "/foo/bar"},
      {"PHP_INI_SCAN_DIR", expected_php_ini_scan_dir},
  };
  for (size_t i = 0; i < sizeof(envs_expected) / sizeof(envs_expected[0]); i++) {
    ASSERT_STREQ(envs->name, envs_expected[i].name);
    ASSERT_STREQ(envs->value, envs_expected[i].value);
    envs = envs->next;
  }
}

UTEST_F(lang_php, language_support_php5) {
  SUPRESS_UNUSED_WARNING();

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  env_t *envs = php_inject_envs(&arena, "5", "/foo/bar");

  ASSERT_EQ(envs_count(envs), (size_t)0);
}
