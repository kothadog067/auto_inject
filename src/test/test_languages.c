#define _GNU_SOURCE

#include <dd/languages.h>

#include "test.h"
#include "utils.h"

UTEST(language, semver_parse) {
  struct {
    const char *input_str;
    bool expected_result;
    size_t expected_major;
    size_t expected_minor;
    size_t expected_patch;
  } tests[] = {
      // OK
      {.input_str = "0.0.0",
       .expected_result = true,
       .expected_major = 0,
       .expected_minor = 0,
       .expected_patch = 0},
      {.input_str = "1.2.3",
       .expected_result = true,
       .expected_major = 1,
       .expected_minor = 2,
       .expected_patch = 3},
      {.input_str = "1.4",
       .expected_result = true,
       .expected_major = 1,
       .expected_minor = 4,
       .expected_patch = 0},
      {.input_str = "8",
       .expected_result = true,
       .expected_major = 8,
       .expected_minor = 0,
       .expected_patch = 0},
      {.input_str = "1.2.3-beta",
       .expected_result = true,
       .expected_major = 1,
       .expected_minor = 2,
       .expected_patch = 3},

      // KO
      {.input_str = "",
       .expected_result = false,
       .expected_major = 0,
       .expected_minor = 0,
       .expected_patch = 0},
      {.input_str = "trente-deux",
       .expected_result = false,
       .expected_major = 0,
       .expected_minor = 0,
       .expected_patch = 0},
      {.input_str = "1.foobar",
       .expected_result = false,
       .expected_major = 0,
       .expected_minor = 0,
       .expected_patch = 0},
      {.input_str = "FF.1.2",
       .expected_result = false,
       .expected_major = 0,
       .expected_minor = 0,
       .expected_patch = 0},
  };

  for (size_t i = 0; i < sizeof(tests) / sizeof(tests[0]); i++) {
    semver_t semver = {0};
    bool result = semver_from_string(tests[i].input_str, &semver);

    ASSERT_EQ(result, tests[i].expected_result);

    if (result) {
      ASSERT_EQ(semver.major, tests[i].expected_major);
      ASSERT_EQ(semver.minor, tests[i].expected_minor);
      ASSERT_EQ(semver.patch, tests[i].expected_patch);
    }
  }
}

void sanitize_sdk_version(char *version, size_t max_len);

UTEST(language, sanitize_sdk_version) {
  struct {
    const char *input_str;
    const char *expected_str;
  } tests[] = {
      {.input_str = "1.2.3\0beta", .expected_str = "1.2.3"},
      {.input_str = "4\r32", .expected_str = "4 32"},
      {.input_str = "1.53.0-SNAPSHOT~13674fd821-pipeline.74694417.beta.sha-13674fd8", .expected_str = "1.53.0-SNAPSHOT~13674fd821-pipeline.74694417.beta.sha-13674fd8"},
  };

  for (size_t i = 0; i < sizeof(tests) / sizeof(tests[0]); i++) {
    char version[128] = {0};
    strcpy(version, tests[i].input_str);

    sanitize_sdk_version(version, sizeof(version) - 1);
    ASSERT_STREQ(tests[i].expected_str, version);
  }
}
