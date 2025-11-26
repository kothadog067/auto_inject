#define _GNU_SOURCE

#include <dd/arena.h>
#include <dd/envs_injector.h>
#include <dd/languages.h>
#include <dd/platform.h>

#include "../lang/php/php.h"

#include "test.h"
#include "utils.h"

#define ARRAY_LENGTH(arr) (sizeof(arr) / sizeof(arr[0]))

env_t *php_inject_envs(arena_t *arena, const char *package_path);
bool php_inject_ignore();

typedef struct {
  const char *name;
  const char *value;
} env_expected_t;

struct lang_php {
  char c;
};

UTEST_F_SETUP(lang_php) {
  SUPRESS_UNUSED_WARNING();
  platform_init(NULL);
}

UTEST_F_TEARDOWN(lang_php) {
  set_language(NULL, NULL);
  SUPRESS_UNUSED_WARNING();
}

UTEST_F(lang_php, inject_envs) {
  SUPRESS_UNUSED_WARNING();

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  // PHP_INI_SCAN_DIR not already set
  {
    const char *expected_php_ini_scan_dir = NULL;
    if (platform_libc() == LIBC_GLIBC) {
      expected_php_ini_scan_dir = ":/foo/bar/linux-gnu/loader";
    } else {
      expected_php_ini_scan_dir = ":/foo/bar/linux-musl/loader";
    }

    env_t *envs = php_inject_envs(&arena, "/foo/bar");
    ASSERT_EQ(envs_count(envs), (size_t)2);
    env_expected_t envs_expected[] = {
        {"DD_LOADER_PACKAGE_PATH", "/foo/bar"},
        {"PHP_INI_SCAN_DIR", expected_php_ini_scan_dir},
    };
    for (size_t i = 0; i < ARRAY_LENGTH(envs_expected); i++) {
      ASSERT_STREQ(envs_expected[i].name, envs->name);
      ASSERT_STREQ(envs_expected[i].value, envs->value);
      envs = envs->next;
    }
  }

  // PHP_INI_SCAN_DIR set with a random path
  {
    setenv("PHP_INI_SCAN_DIR", "/some/path", 1);

    const char *expected_php_ini_scan_dir = NULL;
    if (platform_libc() == LIBC_GLIBC) {
      expected_php_ini_scan_dir = "/some/path:/foo/bar/linux-gnu/loader";
    } else {
      expected_php_ini_scan_dir = "/some/path:/foo/bar/linux-musl/loader";
    }

    env_t *envs = php_inject_envs(&arena, "/foo/bar");
    env_expected_t envs_expected[] = {
        {"DD_LOADER_PACKAGE_PATH", "/foo/bar"},
        {"PHP_INI_SCAN_DIR", expected_php_ini_scan_dir},
    };
    for (size_t i = 0; i < ARRAY_LENGTH(envs_expected); i++) {
      ASSERT_STREQ(envs_expected[i].name, envs->name);
      ASSERT_STREQ(envs_expected[i].value, envs->value);
      envs = envs->next;
    }
  }

  // PHP_INI_SCAN_DIR aloready set with the loader path
  {
    const char *expected_php_ini_scan_dir = NULL;
    if (platform_libc() == LIBC_GLIBC) {
      expected_php_ini_scan_dir = ":/foo/bar/linux-gnu/loader";
    } else {
      expected_php_ini_scan_dir = ":/foo/bar/linux-musl/loader";
    }

    setenv("PHP_INI_SCAN_DIR", expected_php_ini_scan_dir, 1);

    env_t *envs = php_inject_envs(&arena, "/foo/bar");
    env_expected_t envs_expected[] = {
        {"DD_LOADER_PACKAGE_PATH", "/foo/bar"},
        {"PHP_INI_SCAN_DIR", expected_php_ini_scan_dir},
    };
    for (size_t i = 0; i < ARRAY_LENGTH(envs_expected); i++) {
      ASSERT_STREQ(envs_expected[i].name, envs->name);
      ASSERT_STREQ(envs_expected[i].value, envs->value);
      envs = envs->next;
    }
  }
}

UTEST_F(lang_php, ignore) {
  SUPRESS_UNUSED_WARNING();

  set_language(&php_operations, "4");
  ASSERT_TRUE(php_inject_ignore());

  set_language(&php_operations, "5");
  ASSERT_TRUE(php_inject_ignore());

  set_language(&php_operations, "0");
  ASSERT_FALSE(php_inject_ignore());

  set_language(&php_operations, "7");
  ASSERT_FALSE(php_inject_ignore());

  set_language(&php_operations, "8");
  ASSERT_FALSE(php_inject_ignore());

  set_libc("glibc 2.16", true);
  ASSERT_TRUE(php_inject_ignore());

  set_libc("glibc 2.17", true);
  ASSERT_FALSE(php_inject_ignore());

  set_libc("1.2.3", false);  // musl
  ASSERT_FALSE(php_inject_ignore());
}
