#include <windows.h>

#include <shellapi.h>
#include <stdbool.h>
#include <string.h>
#include <stdlib.h>
#include "../../windows/arg_parsing.h"
#include "../test.h"

/**
 * Helper function to compare the results of parse_command_line_to_argv
 * with CommandLineToArgvW.
 * Returns true if they match, false otherwise.
 */
static bool compare_argv_results(
    wchar_t **our_argv,
    int our_argc,
    wchar_t **win_argv,
    int win_argc,
    const char *test_name
) {
  // First check if argc matches
  if (our_argc != win_argc) {
    fprintf(stderr, "[%s] argc mismatch: ours=%d, windows=%d\n", test_name, our_argc, win_argc);
    fflush(stderr);
    return false;
  }

  // Compare each argument
  for (int i = 0; i < our_argc; i++) {
    if (our_argv[i] == NULL && win_argv[i] == NULL) {
      continue;
    }
    if (our_argv[i] == NULL || win_argv[i] == NULL) {
      fprintf(stderr, "[%s] argv[%d] NULL mismatch\n", test_name, i);
      fflush(stderr);
      return false;
    }
    if (wcscmp(our_argv[i], win_argv[i]) != 0) {
      fprintf(stderr, "[%s] argv[%d] mismatch:\n", test_name, i);
      fwprintf(stderr, L"  ours:    '%ls'\n", our_argv[i]);
      fwprintf(stderr, L"  windows: '%ls'\n", win_argv[i]);
      fflush(stderr);
      return false;
    }
  }

  return true;
}

/**
 * Test helper that calls both implementations and compares results.
 * Returns true if they match, false otherwise.
 */
static bool test_cmdline(wchar_t *cmdline, const char *test_name) {
  int our_argc = 0;
  int win_argc = 0;

  // Call our implementation
  wchar_t **our_argv = parse_command_line_to_argv(cmdline, &our_argc);

  // Call Windows implementation
  wchar_t **win_argv = CommandLineToArgvW(cmdline, &win_argc);

  // Both should succeed or both should fail
  if ((our_argv == NULL) != (win_argv == NULL)) {
    fprintf(stderr, "[%s] One implementation succeeded while the other failed\n", test_name);
    fprintf(stderr, "  our_argv=%p, win_argv=%p\n", (void *)our_argv, (void *)win_argv);
    fflush(stderr);
    if (our_argv)
      free(our_argv);
    if (win_argv)
      LocalFree(win_argv);
    return false;
  }

  // If both failed, that's OK
  if (our_argv == NULL && win_argv == NULL) {
    return true;
  }

  // Compare results
  bool match = compare_argv_results(our_argv, our_argc, win_argv, win_argc, test_name);

  // Cleanup
  free(our_argv);
  LocalFree(win_argv);

  return match;
}

// Test cases

UTEST(arg_parsing, simple_args) {
  ASSERT_TRUE(test_cmdline(L"program.exe arg1 arg2", "simple_args"));
}

UTEST(arg_parsing, simple_args_with_spaces) {
  ASSERT_TRUE(test_cmdline(L"program.exe arg1 arg2 arg3", "simple_args_with_spaces"));
}

UTEST(arg_parsing, quoted_args) {
  ASSERT_TRUE(
      test_cmdline(L"\"program.exe\" \"arg with spaces\" \"another quoted arg\"", "quoted_args")
  );
}

UTEST(arg_parsing, mixed_quoted_and_unquoted) {
  ASSERT_TRUE(test_cmdline(
      L"program.exe \"quoted arg\" unquoted \"another quoted\"", "mixed_quoted_and_unquoted"
  ));
}

UTEST(arg_parsing, backslashes_in_path) {
  ASSERT_TRUE(test_cmdline(
      L"program.exe \"C:\\\\path\\\\to\\\\file\" \"D:\\\\another\\\\path\\\\file.txt\"",
      "backslashes_in_path"
  ));
}

UTEST(arg_parsing, escaped_quotes) {
  ASSERT_TRUE(test_cmdline(
      L"program.exe \"arg\\\"with\\\"quotes\" arg2 \"test\\\\\\\"escaped\"", "escaped_quotes"
  ));
}

UTEST(arg_parsing, single_backslash) {
  ASSERT_TRUE(test_cmdline(L"program.exe a\\b c\\d", "single_backslash"));
}

UTEST(arg_parsing, double_backslash) {
  ASSERT_TRUE(test_cmdline(L"program.exe a\\\\b c\\\\d", "double_backslash"));
}

UTEST(arg_parsing, backslash_before_quote) {
  ASSERT_TRUE(test_cmdline(L"program.exe \\\"test\\\"", "backslash_before_quote"));
}

UTEST(arg_parsing, double_backslash_before_quote) {
  ASSERT_TRUE(test_cmdline(L"program.exe \\\\\"test\"", "double_backslash_before_quote"));
}

UTEST(arg_parsing, triple_backslash_before_quote) {
  ASSERT_TRUE(test_cmdline(L"program.exe \\\\\\\"test\"", "triple_backslash_before_quote"));
}

UTEST(arg_parsing, empty_quoted_string) {
  ASSERT_TRUE(test_cmdline(L"program.exe \"\" arg2", "empty_quoted_string"));
}

UTEST(arg_parsing, multiple_empty_quoted_strings) {
  ASSERT_TRUE(test_cmdline(L"program.exe \"\" \"\" \"\"", "multiple_empty_quoted_strings"));
}

UTEST(arg_parsing, leading_spaces) {
  ASSERT_TRUE(test_cmdline(L"   program.exe arg1 arg2", "leading_spaces"));
}

UTEST(arg_parsing, trailing_spaces) {
  ASSERT_TRUE(test_cmdline(L"program.exe arg1 arg2   ", "trailing_spaces"));
}

UTEST(arg_parsing, multiple_spaces_between_args) {
  ASSERT_TRUE(test_cmdline(L"program.exe   arg1    arg2     arg3", "multiple_spaces_between_args"));
}

UTEST(arg_parsing, tabs_between_args) {
  ASSERT_TRUE(test_cmdline(L"program.exe\targ1\targ2\targ3", "tabs_between_args"));
}

UTEST(arg_parsing, mixed_spaces_and_tabs) {
  ASSERT_TRUE(test_cmdline(L"program.exe \t arg1  \t  arg2", "mixed_spaces_and_tabs"));
}

UTEST(arg_parsing, quoted_program_name) {
  ASSERT_TRUE(test_cmdline(
      L"\"C:\\\\Program Files\\\\MyApp\\\\program.exe\" arg1 arg2", "quoted_program_name"
  ));
}

UTEST(arg_parsing, special_chars) {
  ASSERT_TRUE(test_cmdline(L"program.exe !@#$%^&*() arg2", "special_chars"));
}

UTEST(arg_parsing, unicode_chars) {
  ASSERT_TRUE(test_cmdline(
      L"program.exe \u4E2D\u6587 \u65E5\u672C\u8A9E \uD55C\uAD6D\uC5B4", "unicode_chars"
  ));
}

UTEST(arg_parsing, double_quote_inside_quoted_string) {
  ASSERT_TRUE(test_cmdline(L"program.exe \"test\"\"value\"", "double_quote_inside_quoted_string"));
}

UTEST(arg_parsing, only_program_name) {
  ASSERT_TRUE(test_cmdline(L"program.exe", "only_program_name"));
}

UTEST(arg_parsing, complex_backslash_quote_combo) {
  ASSERT_TRUE(test_cmdline(
      L"program.exe \"a\\\\\\\\b\" c\\\\\\\\d \"e\\\\\\\\\\\\f\"", "complex_backslash_quote_combo"
  ));
}

UTEST(arg_parsing, many_backslashes_before_quote) {
  ASSERT_TRUE(test_cmdline(
      L"program.exe \"\\\\\\\\\\\\\\\\\\\\\\\\\\\\\\\\test\"", "many_backslashes_before_quote"
  ));
}

UTEST(arg_parsing, backslash_at_end_of_quoted_string) {
  ASSERT_TRUE(test_cmdline(L"program.exe \"test\\\\\"", "backslash_at_end_of_quoted_string"));
}

UTEST(arg_parsing, odd_backslashes_before_quote) {
  ASSERT_TRUE(test_cmdline(L"program.exe \\\\\\\\\\\"test\"", "odd_backslashes_before_quote"));
}

UTEST(arg_parsing, even_backslashes_before_quote) {
  ASSERT_TRUE(test_cmdline(L"program.exe \\\\\\\\\\\\\"test\"", "even_backslashes_before_quote"));
}

UTEST(arg_parsing, long_argument) {
  wchar_t long_cmd[2048];
  wcscpy(long_cmd, L"program.exe ");
  for (int i = 0; i < 500; i++) {
    wcscat(long_cmd, L"x");
  }
  ASSERT_TRUE(test_cmdline(long_cmd, "long_argument"));
}

UTEST(arg_parsing, many_arguments) {
  wchar_t many_args[2048] = L"program.exe";
  for (int i = 0; i < 100; i++) {
    wchar_t buf[32];
    swprintf(buf, 32, L" arg%d", i);
    wcscat(many_args, buf);
  }
  ASSERT_TRUE(test_cmdline(many_args, "many_arguments"));
}

UTEST(arg_parsing, equal_sign_in_arg) {
  ASSERT_TRUE(test_cmdline(L"program.exe KEY=VALUE ARG=TEST", "equal_sign_in_arg"));
}

UTEST(arg_parsing, quoted_equal_sign) {
  ASSERT_TRUE(test_cmdline(L"program.exe \"KEY=VALUE WITH SPACES\"", "quoted_equal_sign"));
}

UTEST(arg_parsing, at_sign_in_arg) {
  ASSERT_TRUE(test_cmdline(L"program.exe user@domain.com", "at_sign_in_arg"));
}

UTEST(arg_parsing, hyphen_args) {
  ASSERT_TRUE(test_cmdline(L"program.exe -arg1 --arg2 ---arg3", "hyphen_args"));
}

UTEST(arg_parsing, forward_slash_args) {
  ASSERT_TRUE(test_cmdline(L"program.exe /arg1 /arg2:value", "forward_slash_args"));
}

UTEST(arg_parsing, quoted_backslash_at_end) {
  ASSERT_TRUE(test_cmdline(L"program.exe \"path\\\\to\\\\dir\\\\\"", "quoted_backslash_at_end"));
}

UTEST(arg_parsing, mixed_case_unicode) {
  ASSERT_TRUE(test_cmdline(L"program.exe \u00E9\u00C9 \u00F1\u00D1", "mixed_case_unicode"));
}

// Edge case: empty command line should return NULL
UTEST(arg_parsing, empty_cmdline) {
  int argc = 0;
  wchar_t **argv = parse_command_line_to_argv(L"", &argc);
  ASSERT_EQ(argv, (wchar_t **)NULL);
}

// Edge case: NULL command line should return NULL
UTEST(arg_parsing, null_cmdline) {
  int argc = 0;
  wchar_t **argv = parse_command_line_to_argv(NULL, &argc);
  ASSERT_EQ(argv, (wchar_t **)NULL);
}
