// clang-format off
#include <windows.h>
#include <shellapi.h>
// clang-format on

#include "cmd_util.h"
#include "test.h"

/*UTEST(cmd_util, spaces) {*/
/*  int argc = 0;*/
/*  wchar_t **argv = cmdline_to_argv(L"      ", &argc);*/
/*  EXPECT_EQ(0, argc);*/
/*  EXPECT_EQ(NULL, argv[0]);*/
/**/
/*  argc = 0;*/
/*  argv = NULL;*/
/*  argv = cmdline_to_argv(L"\t\t\t", &argc);*/
/*  EXPECT_EQ(0, argc);*/
/*  EXPECT_EQ(NULL, argv[0]);*/
/*}*/

UTEST(cmd_util, behave_like_CommandLineToArgvW) {
  struct TestCase {
    const char *description;
    wchar_t *cmdline;
  };

  struct TestCase cases[] = {
      /*{*/
      /*    .description = "only spaces 1/x",*/
      /*    .cmdline = L"      ",*/
      /*},*/
      /*{*/
      /*    .description = "only spaces 2/x",*/
      /*    .cmdline = L"\t\t\t",*/
      /*},*/
      {
          .description = "single argument",
          .cmdline = L"CallMeDamien",
      },
      {
          .description = "single quoted argument",
          .cmdline = L"\"Call Me Damien\"",  ///< "Call Me Damien"
      },
      {
          .description = "double quoted part can be anywhere within a parameter",
          .cmdline = L"Cal\"l Me D\"amien",  ///< Cal"l Me D"amien
      },
      /*{*/
      /*    .description = "tbd",*/
      /*    .cmdline = L"CallMe\\\"Damien",  ///< CallMe\"Damien*/
      /*},*/
      /*{*/
      /*    .description = "tbd",*/
      /*    .cmdline = L"\"CallMe\\\"Damien\"",  ///< "CallMe\"Damien"*/
      /*},*/
      /*{*/
      /*    .description = "spaces",*/
      /*    .cmdline = L"a b c",*/
      /*},*/
  };

  for (size_t i = 0; i < sizeof(cases) / sizeof(cases[0]); ++i) {
    struct TestCase test = cases[i];

    int argc = 0;
    wchar_t **argv = cmdline_to_argv(test.cmdline, &argc);

    int expected_argc = 0;
    wchar_t **expected_argv = CommandLineToArgvW(test.cmdline, &expected_argc);

    char err_msg[256];
    snprintf(
        err_msg, 256,
        "\n"
        "   Test Case: %s\n"
        "   Cmdline: %ls",
        test.description, test.cmdline
    );

    EXPECT_EQ_MSG(expected_argc, argc, err_msg);
    for (size_t i = 0; i < argc; ++i) {
      EXPECT_WSTREQ_MSG(expected_argv[i], argv[i], err_msg);
    }
  }
}
