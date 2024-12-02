#include "test.h"

#include "dd/inject.h"
#include "dd/version.h"

UTEST(version, semver_compare) {
  typedef struct test_case_t {
    semver_t va;
    semver_t vb;
    int expected_output;
  } test_case_t;
  test_case_t test_cases[] = {
      {
          .va =
              {
                  .major = 1,
                  .minor = 1,
                  .patch = 1,
              },
          .vb =
              {
                  .major = 0,
                  .minor = 10,
                  .patch = 10,
              },
          .expected_output = 1,
      },
      {
          .va =
              {
                  .major = 1,
                  .minor = 1,
                  .patch = 1,
              },
          .vb =
              {
                  .major = 2,
                  .minor = 10,
                  .patch = 10,
              },
          .expected_output = -1,
      },
      {
          .va =
              {
                  .major = 1,
                  .minor = 1,
                  .patch = 1,
              },
          .vb =
              {
                  .major = 1,
                  .minor = 1,
                  .patch = 1,
              },
          .expected_output = 0,
      },
  };
  for (size_t i = 0; i < ARRAY_LENGTH(test_cases); i++) {
    test_case_t *test_case = &test_cases[i];
    ASSERT_EQ_MSG_N(semver_compare(&test_case->va, &test_case->vb),
                    test_case->expected_output, i, "version comparison");
    ASSERT_EQ_MSG_N(semver_compare(&test_case->vb, &test_case->va),
                    -test_case->expected_output, i,
                    "reverse version comparison");
  }
}
