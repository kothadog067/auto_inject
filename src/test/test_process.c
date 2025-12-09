#include "test.h"

#include <dd/inject.h>
#include <dd/process.h>
#include <dd/version.h>

#include "utils.h"

const args_t *read_args(void);

extern char **environ;

#define MAX_ENVARS_FOR_TESTS 256
typedef struct mock_auxv {
  char *argc;
  char *argcvenv[MAX_ENVARS_FOR_TESTS];
  void *AT_EXECFN;
  size_t environ_offset;  // used to indicate where environ is in argcenv
} mock_auxv_t;

static mock_auxv_t mock_aux;

unsigned long getauxval(unsigned long type) {
  (void)type;
  return (unsigned long)&mock_aux.AT_EXECFN;
}

static char **mock_envp(mock_auxv_t *aux) {
  char **argv = &aux->argcvenv[0];
  return &argv[aux->environ_offset + 1];  // skip argv[...] + NULL
}

UTEST(args, expected) {
  // reset args
  set_process_args((args_t){.status = PROCESS_ARGS_UNINITIALIZED});

  // Set up the expected layout
  mock_aux = (mock_auxv_t
  ){.argc = (char *)(uintptr_t)3,
    .argcvenv =
        {(char *)"another", (char *)"goodbye", (char *)"hello",
         NULL,  // end argv
         (char *)"FOO=1", (char *)"BAR=2", NULL},
    .environ_offset = 3};

  void *environ_bkp = environ;
  environ = mock_envp(&mock_aux);
  printf("new environ: %p\n", (void *)environ);

  // Assert we get the expected values.
  const args_t *args = read_args();
  ASSERT_TRUE(args);
  ASSERT_EQ((int)((uintptr_t)mock_aux.argc), args->argc);
  ASSERT_EQ(args->status, PROCESS_ARGS_PARSED);
  ASSERT_EQ((char *)(&mock_aux.argcvenv[0]), (char *)args->argv);

  environ = environ_bkp;
}

UTEST(args, wrong_argc) {
  set_process_args((args_t){.status = PROCESS_ARGS_UNINITIALIZED});

  // Set up the expected layout, but with a wrong argc value.
  // 3 args, 1 argc
  mock_aux = (mock_auxv_t
  ){.argc = (char *)(uintptr_t)1,
    .argcvenv =
        {(char *)"another", (char *)"goodbye", (char *)"hello",
         NULL,  // end argv
         (char *)"FOO=1", (char *)"BAR=2", NULL},
    .environ_offset = 3};

  void *environ_bkp = environ;
  environ = mock_envp(&mock_aux);

  const args_t *args = read_args();

  // Assert the reader catches the mistake.
  ASSERT_NE(args, NULL);
  ASSERT_EQ(args->status, PROCESS_ARGS_MISSMATCH_ERROR);

  environ = environ_bkp;
}

UTEST(args, badlayout) {
  set_process_args((args_t){.status = PROCESS_ARGS_UNINITIALIZED});

  // Set up a bad layout

  // 3 args, 1 argc
  mock_aux = (mock_auxv_t
  ){.argc = (char *)"this should be argc",
    .argcvenv =
        {(char *)"another", (char *)"goodbye", (char *)"hello",
         NULL,  // end argv
         (char *)"FOO=1", (char *)"BAR=2", NULL},
    .environ_offset = 3};

  // Assert the reader catches the mistake.
  void *environ_bkp = environ;
  environ = mock_envp(&mock_aux);

  const args_t *args = read_args();

  // Assert the reader catches the mistake.
  ASSERT_NE(args, NULL);
  ASSERT_EQ(args->status, PROCESS_ARGS_MISSMATCH_ERROR);

  environ = environ_bkp;
}

UTEST(args, environ_not_on_mocked_stack) {
  set_process_args((args_t){.status = PROCESS_ARGS_UNINITIALIZED});

  // Set up a bad layout

  // 3 args, 1 argc
  mock_aux = (mock_auxv_t
  ){.argc = (char *)3,
    .argcvenv =
        {(char *)"another", (char *)"goodbye", (char *)"hello",
         NULL,  // end argv
         (char *)"FOO=1", (char *)"BAR=2", NULL},
    .environ_offset = 3};

  // Assert the reader catches the mistake.
  void *environ_bkp = environ;
  // environ = mock_envp(&mock_aux);

  const args_t *args = read_args();

  // Assert the reader catches the mistake.
  ASSERT_NE(args, NULL);
  ASSERT_EQ(args->status, PROCESS_ENVIRON_IS_BAD);

  environ = environ_bkp;
}
