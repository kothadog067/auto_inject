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

UTEST(strings, path_basename) {
  struct test_case_t {
    const char *path;
    const char *expected;
  } test_cases[] = {
    // NULL input
    {NULL, NULL},
    
    {"C:\\Users\\test\\file.txt", "file.txt"},

    {"/usr/bin/python", "python"},
    {"/home/user/document.pdf", "document.pdf"},
    
    {"", ""},
    {"filename_only", "filename_only"},
    {"trailing\\", ""},
    {"trailing/", ""},
    {"\\", ""},
    {"/", ""},
    {"C:\\", ""},
    
    {"path\\\\file", "file"},
    {"path//file", "file"},
    
    {"C:\\Program Files\\My App\\app.exe", "app.exe"},
    {"path with spaces\\file name.txt", "file name.txt"},
  };

  for (size_t i = 0; i < ARRAY_LENGTH(test_cases); i++) {
    struct test_case_t *test_case = &test_cases[i];
    const char *result = path_basename(test_case->path);
    
    if (test_case->expected == NULL) {
      ASSERT_TRUE(result == NULL);
    } else {
      ASSERT_STREQ(test_case->expected, result);
    }
  }
}