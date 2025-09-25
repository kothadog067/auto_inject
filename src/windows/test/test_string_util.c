// clang-format off
#include <windows.h>
#include <shellapi.h>
// clang-format on
#include <utest/utest.h>
#include "string_util.h"

#define ARRAY_LENGTH(x) sizeof(x) / sizeof(x[0])

#define UTEST_WSTREQ(x, y, msg, is_assert)                                                         \
  do {                                                                                             \
    const wchar_t *xEval = (x);                                                                    \
    const wchar_t *yEval = (y);                                                                    \
    if (UTEST_NULL == xEval || UTEST_NULL == yEval || 0 != wcscmp(xEval, yEval)) {                 \
      UTEST_PRINTF("%s:%i: Failure\n", __FILE__, __LINE__);                                        \
      UTEST_PRINTF("  Expected : \"%s\"\n", xEval);                                                \
      UTEST_PRINTF("    Actual : \"%s\"\n", yEval);                                                \
      if (strlen(msg) > 0) {                                                                       \
        UTEST_PRINTF("   Message : %s\n", msg);                                                    \
      }                                                                                            \
      *utest_result = UTEST_TEST_FAILURE;                                                          \
      if (is_assert) {                                                                             \
        return;                                                                                    \
      }                                                                                            \
    }                                                                                              \
  } while (0)

#define EXPECT_WSTREQ(x, y) UTEST_WSTREQ(x, y, "", 0)

UTEST(string_util, cmdline_to_argv) {
  typedef struct {
    int line;
    const char *name;
    const wchar_t *input;
    struct {
      int argc;
      const wchar_t **argv;
    } expected;
  } test_case;

  test_case cases[] = {
      {
          .line = __LINE__,
          .name = "empty command line",
          .input = L"",
          .expected =
              {
                  .argc = 0,
                  .argv = NULL,
              },
      },
      {
          .line = __LINE__,
          .name = "executable without quotes",
          .input = L"dd-inject.unit-test.exe",
          .expected =
              {
                  .argc = 1, .argv = NULL,
                  /*{L"dd-inject.unit-test.exe", NULL},*/
              },
      },
  };

  for (size_t i = 0; i < ARRAY_LENGTH(cases); ++i) {
    test_case t = cases[i];

    int argc;
    wchar_t **argv = cmdline_to_argv(t.input, &argc);

    int expected_argc;
    /*LPWSTR *expected_argv = CommandLineToArgvW(t.input, &expected_argc);*/

    ASSERT_EQ_MSG(t.expected.argc, argc, t.name);
    if (argv != NULL) {
      EXPECT_WSTREQ(L"", argv[0]);
    }
    /*for (size_t j = 0; j < argc; ++j) {*/
    /*  EXPECT_WSTREQ(t.expected.argv[j], argv[j]);*/
    /*}*/
  }
}
