#define _GNU_SOURCE
#define RUNNING_TESTS

#include <dd/configuration.h>
#include <dd/log.h>
#include "../platform.h"
#include "test.h"
#include "utils.h"

// ----------------------------
// Test fixtures
//
struct platform {
  char c;
};

UTEST_F_SETUP(platform) {
  SUPRESS_UNUSED_WARNING();
  config_init();
}

UTEST_F_TEARDOWN(platform) {
  SUPRESS_UNUSED_WARNING();
  platform_init();
}

// ----------------------------
// Tests
// ----------------------------

#define TEST_HOSTNAME "test-hostname"

#ifndef __APPLE__  // This test is not applicable on macOS, as sethostname is not available
UTEST_F(platform, hostname) {
  SUPRESS_UNUSED_WARNING();
  int res = sethostname(TEST_HOSTNAME, sizeof(TEST_HOSTNAME));
  if (res) {
    perror("sethostname");
  }
  platform_init();
  const char *hostname = platform_hostname();
  ASSERT_TRUE(hostname != NULL);
  ASSERT_STREQ(TEST_HOSTNAME, hostname);
}
#endif

UTEST_F(platform, os_infos) {
  SUPRESS_UNUSED_WARNING();
  char os_release_path[512];

  struct {
    const char *path;
    const char *os_name;
    const char *os_version;
  } tests[] = {
      {"platform/etc_os_release_ubuntu_22.04", "Ubuntu", "22.04.5 LTS (Jammy Jellyfish)"},
      {"platform/etc_os_release_centos_8", "CentOS Linux", "8"},
      {"platform/etc_os_release_alpine_3.21", "Alpine Linux", "3.21.3"},
      {"platform/etc_os_release_debian_12", "Debian GNU/Linux", "12 (bookworm)"},
      {"platform/etc_os_release_amazon_2022", "Amazon Linux", "2022"},
      {"platform/etc_os_release_rhel_8.5", "Red Hat Enterprise Linux", "8.5 (Ootpa)"},
      {"platform/etc_os_release_oracle_8.4", "Oracle Linux Server", "8.4"},
      {"platform/etc_os_release_corrupted_1", "Ubuntu", "22.04.5 LTS (Jammy Jellyfish)"},
      {"platform/etc_os_release_corrupted_2", "", ""},
      {"platform/etc_os_release_no_new_line_at_eof", "Ubuntu", "22.04"},
      {"platform/file_not_found", "", ""},
  };

  for (size_t i = 0; i < sizeof(tests) / sizeof(tests[0]); ++i) {
    platform_init();
    sprintf(os_release_path, "%s%s", TESTS_FIXTURES_DIR, tests[i].path);
    set_os_infos(os_release_path);
    ASSERT_STREQ(tests[i].os_name, platform_os_name());
    ASSERT_STREQ(tests[i].os_version, platform_os_version());
  }
}

UTEST_F(platform, os_infos_read) {
  SUPRESS_UNUSED_WARNING();
  char buf[256];

  struct {
    const char *value;
    const char *expected;
  } tests[] = {
      {"foo", "foo"},
      {"foo bar", "foo bar"},
      {"'foo bar'", "foo bar"},
      {"\"foo bar\"", "foo bar"},
      {"\"foo bar'", "foo bar"},
      {"\"\"\"\"foo bar", "foo bar"},
      {"foo bar\"\"\"\"\"\"\"\"\"\"", "foo bar"},
      {"\"\"", ""},
      {"'''", ""},
  };

  for (size_t i = 0; i < sizeof(tests) / sizeof(tests[0]); ++i) {
    copy_value_trim_quotes(buf, sizeof(buf), tests[i].value);
    ASSERT_STREQ(tests[i].expected, buf);
  }
}

UTEST_F(platform, kernel_infos) {
  SUPRESS_UNUSED_WARNING();
  platform_init();
  const char *kernel_name = platform_kernel_name();
  ASSERT_TRUE(kernel_name != NULL);
  const char *expected_kernel_name = platform_kernel_name();
  // Accept both "Linux" and "Darwin" as valid kernel names
  ASSERT_TRUE(
      strcmp(expected_kernel_name, "Linux") == 0 || strcmp(expected_kernel_name, "Darwin") == 0
  );

  const char *kernel_release = platform_kernel_release();
  ASSERT_TRUE(kernel_release != NULL);

  const char *kernel_version = platform_kernel_version();
  ASSERT_TRUE(kernel_version != NULL);
}
