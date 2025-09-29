#include "test.h"

#include "dd/strings.h"
#include "dd/inject.h"

UTEST(strings, str_remove) {
  char str[1024] = {0};

  struct test_case_t {
    const char *str;
    const char *sub;
    const char *expected;
  } test_cases[] = {
    {"Hello, World!", "World", "Hello, !"},
    {"foobarfoo", "foo", "bar"},
    {"foobarfoo", "42", "foobarfoo"},
    {"foobarfoo", "foobar", "foo"},
    {"foobarfoo", "barfoo", "foo"},
    {"foobarfoo", "", "foobarfoo"},
    {"", "bar", ""},
  };

  for (size_t i = 0; i < ARRAY_LENGTH(test_cases); i++) {
    struct test_case_t *test_case = &test_cases[i];
    memcpy(str, test_case->str, strlen(test_case->str) + 1);
    str_remove(str, test_case->sub);
    ASSERT_STREQ(test_case->expected, str);
  }
}
