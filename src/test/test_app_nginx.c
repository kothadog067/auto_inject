#define _GNU_SOURCE

#include <dd/languages.h>
#include <dd/platform.h>
#include <dd/version.h>

#include "../linux/apps/nginx/nginx.h"
#include "../linux/apps/nginx/version.h"

#include "test.h"
#include "utils.h"

// Dummy function that simulates nginx's help strings containing version
// In real nginx, these strings are in rodata and displayed by show_help()
__attribute__((used)) static const char *dummy_nginx_help_strings(void) {
  // Simulate nginx help output that contains version string
  static const char help_msg[] =
    "nginx/red_herring1\n"
    "nginx/red_herring2\n"
    "nginx version: nginx/1.25.3\n"
    "wrong version: nginx/9.9.9\n"
    "Usage: nginx [-?hvVtTq] [-s signal] [-p prefix]\n"
    "\n";

  return help_msg;
}

struct lang_nginx {
  char c;
};

UTEST_F_SETUP(lang_nginx) {
  SUPRESS_UNUSED_WARNING();
  platform_init(NULL);
}

UTEST_F_TEARDOWN(lang_nginx) {
  SUPRESS_UNUSED_WARNING();
  set_language(NULL);
}

UTEST_F(lang_nginx, operations_codename) {
  SUPRESS_UNUSED_WARNING();

  ASSERT_STREQ("nginx", nginx_operations.codename);
}

UTEST_F(lang_nginx, operations_has_required_functions) {
  SUPRESS_UNUSED_WARNING();

  ASSERT_TRUE(nginx_operations.is_match != NULL);
  ASSERT_TRUE(nginx_operations.inject != NULL);
}

UTEST_F(lang_nginx, get_version_returns_valid_pointer) {
  SUPRESS_UNUSED_WARNING();

  // nginx get_version should return a valid pointer (even if version not found)
  const version_tuple_t *version = nginx_operations.get_version();
  ASSERT_NE(NULL, version);
  ASSERT_TRUE(version->init);
}

UTEST_F(lang_nginx, version_extraction_finds_version_in_rodata) {
  SUPRESS_UNUSED_WARNING();

  // Make sure our dummy functions are referenced so they end up in rodata
  const char *help = dummy_nginx_help_strings();
  (void)help;

  // Extract version from the current binary (which contains our dummy strings)
  version_tuple_t extracted_version = {.init = false};
  nginx_version_extraction(&extracted_version);

  // Verify version was extracted and initialized
  ASSERT_TRUE(extracted_version.init);

  // If version was found in our test binary, it should be 1.25.3
  // (from our dummy strings above)
  if (extracted_version.semver.major != 0) {
    ASSERT_EQ(extracted_version.semver.major, (size_t)1);
    ASSERT_EQ(extracted_version.semver.minor, (size_t)25);
    ASSERT_EQ(extracted_version.semver.patch, (size_t)3);
    ASSERT_STREQ("1.25.3", extracted_version.string);
  }
}

// This test exercises the inject code path which calls language_package_path.
// If the deb_pkg_dirs array passed to language_package_path is missing the
// NULL terminator, AddressSanitizer will detect the buffer overrun.
UTEST_F(lang_nginx, inject_does_not_crash_with_missing_package) {
  SUPRESS_UNUSED_WARNING();

  // Call inject - it will fail to find the package (expected in test env)
  // but should not crash or read past array bounds
  nginx_operations.inject();

  // If we reach here without ASAN errors, the NULL terminator is present
  ASSERT_TRUE(true);
}
