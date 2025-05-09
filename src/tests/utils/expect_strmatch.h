#pragma once

#include <regex.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define EXPECT_STRMATCH(expected_format, actual)                                                   \
  do {                                                                                             \
    char *_regex = strmatch_format_to_regex(expected_format);                                      \
    regex_t _re;                                                                                   \
    if (regcomp(&_re, _regex, REG_EXTENDED | REG_NOSUB) != 0) {                                    \
      fprintf(stderr, "Invalid regex generated from format: %s\n", _regex);                        \
      free(_regex);                                                                                \
      *utest_result = UTEST_TEST_FAILURE;                                                          \
    }                                                                                              \
    if (regexec(&_re, actual, 0, NULL, 0) != 0) {                                                  \
      fprintf(                                                                                     \
          stderr, "EXPECT_STRMATCH failed:\nExpected (format): %s\nActual: %s\nRegex: %s\n",       \
          expected_format, actual, _regex                                                          \
      );                                                                                           \
      *utest_result = UTEST_TEST_FAILURE;                                                          \
    }                                                                                              \
    regfree(&_re);                                                                                 \
    free(_regex);                                                                                  \
  } while (0)

char *strmatch_format_to_regex(const char *format);
