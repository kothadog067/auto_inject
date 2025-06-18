#define _GNU_SOURCE

#include <dd/languages.h>

#include "test.h"
#include "utils.h"

UTEST(language, semver_parse) {
  struct {
    const char *input_str;
    int expected_result;
    int expected_major;
    int expected_minor;
    int expected_patch;
  } tests[] = {
      // OK
      {.input_str = "1.2.3",
       .expected_result = 1,
       .expected_major = 1,
       .expected_minor = 2,
       .expected_patch = 3},
      {.input_str = "1.4",
       .expected_result = 1,
       .expected_major = 1,
       .expected_minor = 4,
       .expected_patch = 0},
      {.input_str = "8",
       .expected_result = 1,
       .expected_major = 8,
       .expected_minor = 0,
       .expected_patch = 0},
      {.input_str = "1.2.3-beta",
       .expected_result = 1,
       .expected_major = 1,
       .expected_minor = 2,
       .expected_patch = 3},
      {.input_str = "",
       .expected_result = 1,
       .expected_major = 0,
       .expected_minor = 0,
       .expected_patch = 0},

      // KO
      {.input_str = "trente-deux",
       .expected_result = 0,
       .expected_major = 0,
       .expected_minor = 0,
       .expected_patch = 0},
      {.input_str = "1.foobar",
       .expected_result = 0,
       .expected_major = 0,
       .expected_minor = 0,
       .expected_patch = 0},
      {.input_str = "FF.1.2",
       .expected_result = 0,
       .expected_major = 0,
       .expected_minor = 0,
       .expected_patch = 0},
  };

  for (size_t i = 0; i < sizeof(tests) / sizeof(tests[0]); i++) {
    semver_t semver = {0};
    int result = parse_semver_string(tests[i].input_str, &semver);

    ASSERT_EQ(result, tests[i].expected_result);

    if (result) {
      ASSERT_EQ(semver.major, tests[i].expected_major);
      ASSERT_EQ(semver.minor, tests[i].expected_minor);
      ASSERT_EQ(semver.patch, tests[i].expected_patch);
    }
  }
}
