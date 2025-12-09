#define _GNU_SOURCE

#include <dd/languages.h>
#include <dd/process.h>

#include "../lang/python/evals.h"

#include "test.h"
#include "utils.h"

UTEST(language, python_entrypoint_file) {
  struct {
    args_t args;
    const char *expected_result;
    const char *description;
  } tests[] = {
      // Empty cmdline, only python executable
      {
          .args = {.argc = 1, .argv = (char *[]){(char *)"python"}},
          .expected_result = NULL,
          .description = "Empty cmdline, only python executable",
      },

      // python executable with module, no entry file
      {
          .args =
              {.argc = 3, .argv = (char *[]){(char *)"python", (char *)"-m", (char *)"something"}},
          .expected_result = NULL,
          .description = "python executable with module, no entry file",
      },

      // code evaluation, ignore entry file
      {
          .args =
              {.argc = 4,
               .argv = (char *[]){(char *)"python", (char *)"-c", (char *)"'print(\"hi\")'",
                                  (char *)"/path/to/some/file.py"}},
          .expected_result = NULL,
          .description = "code evaluation, ignore entry file",
      },

      // execute with an option that takes no value
      {
          .args =
              {.argc = 3,
               .argv = (char *[]){(char *)"python", (char *)"-no_arg_option",
                                  (char *)"/path/to/somefile.py"}},
          .expected_result = "/path/to/somefile.py",
          .description = "execute with an option that takes no value",
      },

      // execute with an option that takes value (-X)
      {
          .args =
              {.argc = 4,
               .argv = (char *[]){(char *)"python", (char *)"-X", (char *)"some_opt",
                                  (char *)"/path/to/somefile.py"}},
          .expected_result = "/path/to/somefile.py",
          .description = "execute with an option that takes value (-X)",
      },

      // execute with an option that takes value (-W)
      {
          .args =
              {.argc = 4,
               .argv = (char *[]){(char *)"python", (char *)"-W", (char *)"some_opt",
                                  (char *)"/path/to/somefile.py"}},
          .expected_result = "/path/to/somefile.py",
          .description = "execute with an option that takes value (-W)",
      },

      // one valid option with value and one invalid option with value
      {
          .args =
              {.argc = 5,
               .argv = (char *[]){(char *)"python", (char *)"-W", (char *)"some_opt", (char *)"-X",
                                  (char *)"/path/to/somefile.py"}},
          .expected_result = NULL,
          .description = "one valid option with value and one invalid option with value",
      },

      // option with value, module and file
      {
          .args =
              {.argc = 7,
               .argv = (char *[]){(char *)"python", (char *)"-W", (char *)"some_opt", (char *)"-m",
                                  (char *)"some module", (char *)"/path/to/somefile.py"}},
          .expected_result = NULL,
          .description = "option with value, module and file",
      },
      {
          .args =
              {.argc = 4,
               .argv = (char *[]){(char *)"python", (char *)"/path/to/somefile.py", (char *)"a",
                                  (char *)"b"}},
          .expected_result = "/path/to/somefile.py",
          .description = "entry file and extra arguments",
      },
  };

  for (size_t i = 0; i < sizeof(tests) / sizeof(tests[0]); i++) {
    python_parse_cmdline(&(tests[i].args));
    const char *evaluated = python_get_entrypoint_file();
    if (!tests[i].expected_result) {
      EXPECT_EQ(tests[i].expected_result, evaluated);
    } else {
      EXPECT_STREQ(tests[i].expected_result, evaluated);
    }
  }
}
