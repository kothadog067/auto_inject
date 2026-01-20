#define _GNU_SOURCE

#include <dd/languages.h>
#include <dd/platform.h>
#include <dd/version.h>

#include "../linux/apps/nginx/nginx.h"
#include "../linux/apps/nginx/version.h"

#include "test.h"
#include "utils.h"
#include "mocks/mock_dl_iterate_phdr.h"

// Macro to create a mocked nginx version string for testing
// Usage: MOCK_NGINX_VERSION("1.25.3") { ... test code ... }
#define MOCK_NGINX_VERSION(version_str) \
  char _mock_nginx_buffer[256]; \
  snprintf(_mock_nginx_buffer, sizeof(_mock_nginx_buffer), \
           "nginx version: nginx/%s\nUsage: nginx [-?hvVtTq]", version_str); \
  MOCK_DL_ITERATE_PHDR(_mock_nginx_buffer, sizeof(_mock_nginx_buffer))

// Dummy data that simulates nginx's help strings containing version
// In real nginx, these strings are in rodata and displayed by show_help()
// Non-static so it has external linkage and won't be optimized away
__attribute__((used))
const char dummy_nginx_help_msg[] =
  "nginx/red_herring1\n"
  "nginx/red_herring2\n"
  "nginx version: nginx/1.25.3\n"
  "wrong version: nginx/9.9.9\n"
  "Usage: nginx [-?hvVtTq] [-s signal] [-p prefix]\n"
  "\n";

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

  // Reference the dummy data to ensure it's not optimized away
  (void)dummy_nginx_help_msg;

  // Extract version from the current binary (which contains our dummy strings)
  version_tuple_t extracted_version = {.init = false};
  nginx_version_extraction(&extracted_version);

  // Verify version was extracted and initialized
  ASSERT_TRUE(extracted_version.init);

  ASSERT_EQ(extracted_version.semver.major, (size_t)1);
  ASSERT_EQ(extracted_version.semver.minor, (size_t)25);
  ASSERT_EQ(extracted_version.semver.patch, (size_t)3);
  ASSERT_STREQ("1.25.3", extracted_version.string);
}


UTEST_F(lang_nginx, version_extraction_finds_vaaaersion_in_rodata) {
  SUPRESS_UNUSED_WARNING();

  // Reference the dummy data to ensure it's not optimized away
  (void)dummy_nginx_help_msg;

  // Extract version from the current binary (which contains our dummy strings)
  version_tuple_t extracted_version = {.init = false};
  nginx_version_extraction(&extracted_version);

  // Verify version was extracted and initialized
  ASSERT_TRUE(extracted_version.init);

  ASSERT_EQ(extracted_version.semver.major, (size_t)1);
  ASSERT_EQ(extracted_version.semver.minor, (size_t)25);
  ASSERT_EQ(extracted_version.semver.patch, (size_t)3);
  ASSERT_STREQ("1.25.3", extracted_version.string);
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

UTEST_F(lang_nginx, version_extraction_with_mock_1_24_0) {
  SUPRESS_UNUSED_WARNING();

  MOCK_NGINX_VERSION("1.24.0") {
    version_tuple_t extracted_version = {.init = false};
    nginx_version_extraction(&extracted_version);

    ASSERT_TRUE(extracted_version.init);
    ASSERT_EQ(extracted_version.semver.major, (size_t)1);
    ASSERT_EQ(extracted_version.semver.minor, (size_t)24);
    ASSERT_EQ(extracted_version.semver.patch, (size_t)0);
    ASSERT_STREQ("1.24.0", extracted_version.string);
  }
}

UTEST_F(lang_nginx, version_extraction_with_mock_1_26_2) {
  SUPRESS_UNUSED_WARNING();

  MOCK_NGINX_VERSION("1.26.2") {
    version_tuple_t extracted_version = {.init = false};
    nginx_version_extraction(&extracted_version);

    ASSERT_TRUE(extracted_version.init);
    ASSERT_EQ(extracted_version.semver.major, (size_t)1);
    ASSERT_EQ(extracted_version.semver.minor, (size_t)26);
    ASSERT_EQ(extracted_version.semver.patch, (size_t)2);
    ASSERT_STREQ("1.26.2", extracted_version.string);
  }
}

UTEST_F(lang_nginx, version_extraction_with_mock_2_0_0) {
  SUPRESS_UNUSED_WARNING();

  MOCK_NGINX_VERSION("2.0.0") {
    version_tuple_t extracted_version = {.init = false};
    nginx_version_extraction(&extracted_version);

    ASSERT_TRUE(extracted_version.init);
    ASSERT_EQ(extracted_version.semver.major, (size_t)2);
    ASSERT_EQ(extracted_version.semver.minor, (size_t)0);
    ASSERT_EQ(extracted_version.semver.patch, (size_t)0);
    ASSERT_STREQ("2.0.0", extracted_version.string);
  }
}

UTEST_F(lang_nginx, version_extraction_with_mock_1_10_3) {
  SUPRESS_UNUSED_WARNING();

  MOCK_NGINX_VERSION("1.10.3") {
    version_tuple_t extracted_version = {.init = false};
    nginx_version_extraction(&extracted_version);

    ASSERT_TRUE(extracted_version.init);
    ASSERT_EQ(extracted_version.semver.major, (size_t)1);
    ASSERT_EQ(extracted_version.semver.minor, (size_t)10);
    ASSERT_EQ(extracted_version.semver.patch, (size_t)3);
    ASSERT_STREQ("1.10.3", extracted_version.string);
  }
}

UTEST_F(lang_nginx, version_extraction_with_mock_invalid_skips_invalid) {
  SUPRESS_UNUSED_WARNING();

  MOCK_NGINX_VERSION("invalid.version") {
    version_tuple_t extracted_version = {.init = false};
    nginx_version_extraction(&extracted_version);

    // Should still find a valid version (from real binary or mock), but NOT "invalid.version"
    // The mock adds data but doesn't replace real data, so other valid versions may be found
    ASSERT_TRUE(extracted_version.init);
    ASSERT_STRNE("invalid.version", extracted_version.string);
  }
}
