#define _GNU_SOURCE

#include <dd/arena.h>
#include <dd/envs_injector.h>
#include <dd/languages.h>
#include <dd/platform.h>
#include <dd/version.h>

#include "../lang/php/php.h"

#include "mocks/mock_confstr.h"

#include "test.h"
#include "utils.h"

#define ARRAY_LENGTH(arr) (sizeof(arr) / sizeof(arr[0]))

env_t *php_inject_envs(arena_t *arena, const char *package_path);
bool php_inject_ignore(const semver_t *semver);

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
  set_language(NULL);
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

  static const version_tuple_t php_version_000 = GEN_SEMVER_VERSION_VAR(0, 0, 0);
  set_language(&php_operations);
  ASSERT_FALSE(php_inject_ignore(&php_version_000.semver));

  static const version_tuple_t php_version_400 = GEN_SEMVER_VERSION_VAR(4, 0, 0);
  set_language(&php_operations);
  ASSERT_TRUE(php_inject_ignore(&php_version_400.semver));

  static const version_tuple_t php_version_500 = GEN_SEMVER_VERSION_VAR(5, 0, 0);
  set_language(&php_operations);
  ASSERT_TRUE(php_inject_ignore(&php_version_500.semver));

  static const version_tuple_t php_version_700 = GEN_SEMVER_VERSION_VAR(7, 0, 0);
  set_language(&php_operations);
  ASSERT_FALSE(php_inject_ignore(&php_version_700.semver));

  static const version_tuple_t php_version_800 = GEN_SEMVER_VERSION_VAR(8, 0, 0);
  set_language(&php_operations);
  ASSERT_FALSE(php_inject_ignore(&php_version_800.semver));

  set_global_conf_glibc_string("glibc 2.16");
  platform_init(NULL);
  ASSERT_TRUE(php_inject_ignore(&php_version_700.semver));

  set_global_conf_glibc_string("glibc 2.17");
  platform_init(NULL);
  ASSERT_FALSE(php_inject_ignore(&php_version_700.semver));

  set_global_conf_musl();
  platform_init(NULL);
  ASSERT_FALSE(php_inject_ignore(&php_version_700.semver));
}
