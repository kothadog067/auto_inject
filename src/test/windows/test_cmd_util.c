// clang-format off
#include <windows.h>
#include <shellapi.h>
// clang-format on

#include "cmd_util.h"
#include "test.h"

UTEST(cmd_util, spaces) {
  int argc = 0;
  wchar_t **argv = cmdline_to_argv(L"      ", &argc);
  EXPECT_EQ(0, argc);
  EXPECT_EQ(NULL, argv[0]);

  argc = 0;
  argv = NULL;
  argv = cmdline_to_argv(L"\t\t\t", &argc);
  EXPECT_EQ(0, argc);
  EXPECT_EQ(NULL, argv[0]);
}

UTEST(cmd_util, behave_like_CommandLineToArgvW) {
  struct TestCase {
    const char *description;
    wchar_t *cmdline;
  };

  struct TestCase cases[] = {
      {
          .description = "spaces",
          .cmdline = L"a b c",
      },
      {
          .description = "single argument",
          .cmdline = L"CallMeDamien",
      },
      {
          .description = "single quoted argument",
          .cmdline = L"\"Call Me Damien\"",
      },

  };

  for (size_t i = 0; i < sizeof(cases) / sizeof(cases[0]); ++i) {
    struct TestCase test = cases[i];

    int argc = 0;
    wchar_t **argv = cmdline_to_argv(test.cmdline, &argc);

    int expected_argc = 0;
    wchar_t **expected_argv = CommandLineToArgvW(test.cmdline, &expected_argc);

    ASSERT_EQ(expected_argc, argc);
    for (size_t i = 0; i < argc; ++i) {
      EXPECT_WSTREQ(expected_argv[i], argv[i]);
    }
  }
}
