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

#define GEN_SEMVER_VERSION_VAR(M, m, p) \
{ \
        .semver = { \
         .major = M, \
         .minor = m, \
         .patch = p  \
        }, \
        .string = #M"."#m"."#p \
};
