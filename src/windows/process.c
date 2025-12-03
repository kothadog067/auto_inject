#include <dd/log.h>
#include <dd/process.h>

#include "../process.h"

// clang-format off
#include <windows.h>
#include <shellapi.h>
#include <string.h>
// clang-format on

#include "arg_parsing.h"

static char process_path[MAX_PATH + 1] = {0};  // main executable path
static char *process_exec_name = NULL;         // main executable name
static args_t process_args = {.argc = PROCESS_ARGS_UNINITIALIZED, .argv = NULL};

static void free_array(char **arr, size_t size) {
  for (size_t i = 0; i < size; ++i) {
    free(arr[i]);
  }
  free(arr);
}

// Converts a wide-character (wchar_t) string to a standard C (char) string
// using UTF-8 encoding.
static char *wchar_to_utf8(wchar_t *wstr) {
  if (wstr == NULL) {
    return NULL;
  }

  size_t size_required = WideCharToMultiByte(CP_UTF8, 0, wstr, -1, NULL, 0, NULL, NULL);

  char *cstr = (char *)malloc(size_required);
  if (cstr == NULL) {
    DD_LOG_ERROR(
        "failed to allocate memory for wide-to-multibyte string conversion (requested size: %zu "
        "bytes)",
        size_required
    );
    return NULL;
  }

  if (0 == WideCharToMultiByte(CP_UTF8, 0, wstr, -1, cstr, size_required, NULL, NULL)) {
    DD_LOG_ERROR("conversion to UTF-8 failed (error code = %ld)", GetLastError());
    free(cstr);
    return NULL;
  }

  return cstr;
}

bool process_init(void) {
  // Init `process_path`.
  // The last byte is reserved for the null-terminator (that can be missing on Windows XP), so we
  // need to pass sizeof(process_path) - 1
  if (!GetModuleFileNameA(NULL, process_path, sizeof(process_path) - 1)) {
    process_path[0] = '\0';
  }

  // Extract just the filename from the full path
  process_exec_name = strrchr(process_path, '\\');
  if (!process_exec_name) {
    process_exec_name = strrchr(process_path, '/');
  }
  process_exec_name = process_exec_name ? process_exec_name + 1 : process_path;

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

  for (size_t i = 0; i < argc; ++i) {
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

args_t *process_get_args(void) {
  if (process_args.argc <= 0) {
    return NULL;
  }

  return &process_args;
}

bool is_environ_original_envp(void) {
  // Not supported on Windows.
  return true;
}

char *process_main_exec_path(void) {
  return process_path;
}

const char *process_exe() {
  return process_exec_name;
}
