#include <stdio.h>
#include <utest/utest.h>

// NOTE(@dmehala): Workaround until we define cross-platform `setenv` and `unsetenv`
#if _MSC_VER
#define setenv(a, b, c) _putenv_s(a, b)
#define unsetenv(a) _putenv_s(a, "")
#endif

#define ASSERT_EQ_MSG_N(a, b, test_idx, msg)                                                       \
  do {                                                                                             \
    char msg_buf[128] = {0};                                                                       \
    snprintf(msg_buf, sizeof(msg_buf), "test %d: %s", (int)test_idx, msg);                         \
    ASSERT_EQ_MSG(a, b, msg_buf);                                                                  \
  } while (0)

#define EXPECT_WSTREQ(x, y) UTEST_WSTREQ(x, y, "", 0)
#define EXPECT_WSTREQ_MSG(x, y, msg) UTEST_WSTREQ(x, y, msg, 0)
#define ASSERT_WSTREQ(x, y) UTEST_WSTREQ(x, y, "", 1)
#define ASSERT_WSTREQ_MSG(x, y, msg) UTEST_WSTREQ(x, y, msg, 1)

#define UTEST_WSTREQ(x, y, msg, is_assert)                                                         \
  UTEST_SURPRESS_WARNING_BEGIN do {                                                                \
    const wchar_t *xEval = (x);                                                                    \
    const wchar_t *yEval = (y);                                                                    \
    if (UTEST_NULL == xEval || UTEST_NULL == yEval || 0 != wcscmp(xEval, yEval)) {                 \
      UTEST_PRINTF("%s:%i: Failure\n", __FILE__, __LINE__);                                        \
      UTEST_PRINTF("  Expected : \"%ls\"\n", xEval);                                               \
      UTEST_PRINTF("    Actual : \"%ls\"\n", yEval);                                               \
      if (strlen(msg) > 0) {                                                                       \
        UTEST_PRINTF("   Message : %s\n", msg);                                                    \
      }                                                                                            \
      *utest_result = UTEST_TEST_FAILURE;                                                          \
      if (is_assert) {                                                                             \
        return;                                                                                    \
      }                                                                                            \
    }                                                                                              \
  }                                                                                                \
  while (0)                                                                                        \
  UTEST_SURPRESS_WARNING_END
