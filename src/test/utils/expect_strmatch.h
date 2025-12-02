#pragma once

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define EXPECT_STRMATCH(expected_format, actual)                                                   \
  do {                                                                                             \
    char *_regex = strmatch_format_to_regex(expected_format);                                      \
    int _match_result = strmatch_regex_match(_regex, actual);                                      \
    if (_match_result < 0) {                                                                       \
      fprintf(stderr, "Invalid regex generated from format: %s\n", _regex);                        \
      free(_regex);                                                                                \
      *utest_result = UTEST_TEST_FAILURE;                                                          \
    } else if (_match_result == 0) {                                                               \
      fprintf(                                                                                     \
          stderr, "EXPECT_STRMATCH failed:\nExpected (format): %s\nActual: %s\nRegex: %s\n",       \
          expected_format, actual, _regex                                                          \
      );                                                                                           \
      *utest_result = UTEST_TEST_FAILURE;                                                          \
    }                                                                                              \
    free(_regex);                                                                                  \
  } while (0)

char *strmatch_format_to_regex(const char *format);
int strmatch_regex_match(const char *regex, const char *text);
