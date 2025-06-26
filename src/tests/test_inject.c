#define _GNU_SOURCE

#include "test.h"
#include "utils.h"

#include <dd/inject.h>
#include "../inject.h"

UTEST(inject, inject_result) {
  struct {
    inject_result_t input_result;
    inject_result_class_t input_class;
    const char *input_reason;
    const char *expected_reason;

  } tests[] = {
      {INJECT_RESULT_SUCCESS, INJECT_RESULT_CLASS_SUCCESS, "test reason", "test reason"},
      {INJECT_RESULT_SKIPPED, INJECTION_RESULT_CLASS_UNKNOWN, "unknown language", "unknown language"
      },
      {INJECT_RESULT_ERROR, INJECTION_RESULT_CLASS_UNKNOWN, "disabled reason", "disabled reason"},
  };

  for (size_t i = 0; i < sizeof(tests) / sizeof(tests[0]); i++) {
    inject_result_set(tests[i].input_result, tests[i].input_class, "%s", tests[i].input_reason);
    EXPECT_EQ(inject_result(), tests[i].input_result);
    EXPECT_EQ(inject_result_class(), tests[i].input_class);
    EXPECT_STREQ(inject_result_reason(), tests[i].expected_reason);
  }
}

UTEST(inject, inject_reason_formatting) {
  inject_result_set(INJECT_RESULT_SUCCESS, INJECT_RESULT_CLASS_SUCCESS, "foo %s", "bar");
  EXPECT_STREQ(inject_result_reason(), "foo bar");
}

UTEST(inject, inject_result_too_long) {
  char long_reason[300];
  for (int i = 0; i < 299; i++) {
    long_reason[i] = 'a';
  }
  long_reason[299] = '\0';

  inject_result_set(INJECT_RESULT_ERROR, INJECTION_RESULT_CLASS_UNKNOWN, "%s", long_reason);

  EXPECT_EQ(strlen(inject_result_reason()), (size_t)MAX_REASON_LENGTH - 1);
}