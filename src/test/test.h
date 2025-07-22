#include <stdio.h>
#include "../deps/utest/utest.h"

#define ASSERT_EQ_MSG_N(a, b, test_idx, msg)                                                       \
  do {                                                                                             \
    char msg_buf[128] = {0};                                                                       \
    snprintf(msg_buf, sizeof(msg_buf), "test %d: %s", (int)test_idx, msg);                         \
    ASSERT_EQ_MSG(a, b, msg_buf);                                                                  \
  } while (0)
