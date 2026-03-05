#include <dd/log.h>
#include <dd/process.h>
#include <dd/workload_selection.h>

#include <dd/strings.h>

// clang-format off
#include <windows.h>
#include <shellapi.h>
#include <string.h>
#include <direct.h> // _getcwd
// clang-format on

#include "arg_parsing.h"

static char process_path[MAX_PATH + 1] = {0};  // main executable path
static const char *process_exec_name = NULL;   // main executable name
static args_t process_args = {.argc = PROCESS_ARGS_UNINITIALIZED, .argv = NULL};

static void free_array(char **arr, size_t size) {
  for (size_t i = 0; i < size; ++i) {
    free(arr[i]);
  }
  free(arr);
}

static void update_policies(void) {
  wls_set_process_exe(process_exe());
  wls_set_process_exe_full_path(process_main_exec_path());
  char *cwd;
  if ((cwd = _getcwd(NULL, 0)) != NULL) {
    wls_set_process_cwd(cwd);
  }

  // the value is ignored, but we need to set it to ensure the evaluator is registered
  wls_set_process_argv("");
  wls_set_process_argv_0(process_args.argc >= 1 ? process_args.argv[0] : "");
  wls_set_process_argv_1(process_args.argc >= 2 ? process_args.argv[1] : "");
  wls_set_process_argv_2(process_args.argc >= 3 ? process_args.argv[2] : "");
  wls_set_process_argv_3(process_args.argc >= 4 ? process_args.argv[3] : "");
  wls_set_process_argv_4(process_args.argc >= 5 ? process_args.argv[4] : "");
  wls_set_process_argv_5(process_args.argc >= 6 ? process_args.argv[5] : "");
  wls_set_process_argv_n(process_args.argc >= 1 ? process_args.argv[process_args.argc - 1] : "");
}

bool process_init(void) {
  // Init `process_path`.
  // The last byte is reserved for the null-terminator (that can be missing on Windows XP), so we
  // need to pass sizeof(process_path) - 1
  if (!GetModuleFileNameA(NULL, process_path, sizeof(process_path) - 1)) {
    process_path[0] = '\0';
  }

  // Extract just the filename from the full path
  process_exec_name = path_basename(process_path);

  // Init `process_args`.
  int argc = 0;
  wchar_t *command_line = GetCommandLineW();
  wchar_t **argv_w = parse_command_line_to_argv(command_line, &argc);
  if (argv_w == NULL) {
    return false;
  }

  // Convert from wide-char to UTF-8
  char **argv = calloc(argc, sizeof(char *));
  if (argv == NULL) {
    DD_LOG_ERROR("failed to allocate argv array");
    free(argv_w);
    return false;
  }

  for (size_t i = 0; i < (size_t)argc; ++i) {
    argv[i] = wchar_to_utf8(argv_w[i]);
    if (argv[i] == NULL) {
      DD_LOG_ERROR("failed to convert argv[%zu] from wide-char to UTF-8", i);
      free_array(argv, i);
      free(argv_w);
      return false;
    }
  }

  free(argv_w);

  process_args.argc = argc;
  process_args.argv = argv;

  update_policies();

  return true;
}

void process_teardown(void) {
  if (process_args.argc < 0) {
    return;
  }
  free_array(process_args.argv, process_args.argc);
  process_args.argc = PROCESS_ARGS_UNINITIALIZED;
  process_args.argv = NULL;
  process_path[0] = '\0';
  process_exec_name = NULL;
}

const args_t *process_get_args(void) {
  if (process_args.argc <= 0) {
    return NULL;
  }

  return &process_args;
}

bool is_environ_original_envp(void) {
  // Not supported on Windows.
  return true;
}

const char *process_main_exec_path(void) {
  return process_path;
}

const char *process_exe(void) {
  return process_exec_name;
}
