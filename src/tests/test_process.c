#define _GNU_SOURCE
#include "test.h"

#include <dd/inject.h>
#include <dd/process.h>
#include <dd/version.h>
#include "../process.h"

UTEST(args, expected) {
  // Set up the expected layout

  // 3 args, 1 argc
  const char *argc_argv[4] = {0};

  int *argc = (int *)argc_argv;
  *argc = 3;

  argc_argv[1] = "hello";
  argc_argv[2] = "goodbye";
  argc_argv[3] = "another";

  // Assert we get the expected values.
  args_t args = {0};
  result res = read_args(&args, (void **)(argc_argv + 3), 100);
  ASSERT_FALSE_MSG(is_error(res), res.msg);
  ASSERT_EQ(3, args.argc);
  ASSERT_EQ((char *)(argc_argv + 1), (char *)args.argv);
}

UTEST(args, wrong_argc) {
  // Set up the expected layout, but with a wrong argc value.

  // 3 args, 1 argc
  const char *argc_argv[4] = {0};

  int *argc = (int *)argc_argv;
  *argc = 4;  // 3 args, but we set argc == 4

  argc_argv[1] = "hello";
  argc_argv[2] = "goodbye";
  argc_argv[3] = "another";

  // Assert the reader catches the mistake.
  args_t args = {0};
  result res = read_args(&args, (void **)(argc_argv + 3), 100);
  ASSERT_TRUE_MSG(is_error(res), "expected read_args to fail with an error, but got none.");
}

UTEST(args, badlayout) {
  // Set up a bad layout

  // 3 args, 1 argc
  const char *argc_argv[4] = {0};
  argc_argv[0] = "this should be argc";
  argc_argv[1] = "hello";
  argc_argv[2] = "goodbye";
  argc_argv[3] = "another";

  // Assert the reader catches the mistake.
  args_t args = {0};
  result res = read_args(&args, (void **)(argc_argv + 3), 100);
  ASSERT_TRUE_MSG(is_error(res), "expected read_args to fail with an error, but got none.");
}

UTEST(args, unfortunate_layout) {
  // Set up a layout that is wrong, but mimics a correct layout in a way
  // that defeats all our safety checks.
  //
  // I don't think this is very valuable, but it might be good to know that it's
  // technically possible.
  //
  // There would have to be some region of memory laid out exactly like we expect
  // *and* we would have to accidentally pass it to read_args.
  const char *argc_argv[8] = {0};

  int *not_argc = (int *)argc_argv;
  *not_argc = 7;  // some random memory value happens to be 7

  argc_argv[1] = "1";
  argc_argv[2] = "2";
  argc_argv[3] = "3";
  argc_argv[4] = "some other stuff";
  argc_argv[5] = "hello";
  argc_argv[6] = "goodbye";
  argc_argv[7] = "another";

  // Assert we get the expected values.
  args_t args = {0};
  result res = read_args(&args, (void **)(argc_argv + 7), 100);
  // In reality, this location was not correct, but the layout validated.
  ASSERT_FALSE_MSG(is_error(res), res.msg);
  ASSERT_EQ(7, args.argc);
  ASSERT_EQ((char *)(argc_argv + 1), (char *)args.argv);
}

UTEST(process, starttime) {
  typedef struct test_case_t {
    const char *statfile;
    int64_t expect;
  } test_case_t;

  test_case_t cases[] = {
      {
          .statfile =
              "2145876 (cat) R 2018498 2145876 2018498 34816 2145876 4194304 88 0 0 0 0 0 0 0 20 0 "
              "1 0 200442415 8720384 480 18446744073709551615 107812290953216 107812290968449 "
              "140735371374416 0 0 0 0 0 0 0 0 0 17 0 0 0 0 0 0 107812290980528 107812290981992 "
              "107813275222016 140735371378071 140735371378091 140735371378091 140735371382763 0",
          .expect = 200442415,
      },
      {
          .statfile = "2145876 (cat) (insane_proc_name) R 2018498 2145876 2018498 34816 2145876 "
                      "4194304 88 0 0 0 0 0 0 0 20 0 1 0 200442415 8720384 480 "
                      "18446744073709551615 107812290953216 107812290968449 140735371374416 0 0 0 "
                      "0 0 0 0 0 0 17 0 0 0 0 0 0 107812290980528 107812290981992 107813275222016 "
                      "140735371378071 140735371378091 140735371378091 140735371382763 0",
          .expect = 200442415,
      },
      {
          .statfile =
              "2145876 "
              "(cataou.ua832crdua)))(((()()()(((((())))))),3483927p82saonehunch&*&^#*@&^*@#&((((((("
              "() R 2018498 2145876 2018498 34816 2145876 4194304 88 0 0 0 0 0 0 0 20 0 1 0 "
              "200442415 8720384 480 18446744073709551615 107812290953216 107812290968449 "
              "140735371374416 0 0 0 0 0 0 0 0 0 17 0 0 0 0 0 0 107812290980528 107812290981992 "
              "107813275222016 140735371378071 140735371378091 140735371378091 140735371382763 0",
          .expect = 200442415,
      },
  };

  for (size_t i = 0; i < ARRAY_LENGTH(cases); i++) {
    FILE *f = fmemopen((char *)cases[i].statfile, strlen(cases[i].statfile), "r");
    int64_t time = parse_starttime(f);
    ASSERT_EQ(cases[i].expect, time);
    fclose(f);
  }
}

UTEST(process, command_line) {
  const char *arr[] = {"abcdefg", "hijklmnop", "qrs", "tuv", "wx", "y", "and", "z", NULL};
  args_t args = {
      .argv = arr,
  };

  // Make sure we correctly parse when we have room.
  result r = set_process_command_line(&args, 500);
  ASSERT_TRUE(is_ok(r));
  const char *cmdline = process_command_line();
  ASSERT_STREQ("abcdefg hijklmnop qrs tuv wx y and z", cmdline);

  // This should never happen, but we should test the case where somehow args are bigger than the
  // max.
  r = set_process_command_line(&args, 20);
  ASSERT_FALSE(is_ok(r));
  cmdline = process_command_line();
  ASSERT_EQ((char *)NULL, cmdline);
}
