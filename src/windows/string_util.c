#include "string_util.h"
#include <stdbool.h>
#include <windows.h>

static bool is_wspace(wchar_t c) {
  return c == ' ' || c == '\t';
}

wchar_t **cmdline_to_argv(const wchar_t *cmdline, int *argc) {
  if (argc == NULL) {
    return NULL;
  }

  if (cmdline == NULL) {
    *argc = 0;
    return NULL;
  }

  wchar_t **argv =
      LocalAlloc(LMEM_FIXED, (128) * sizeof(WCHAR *) + (lstrlenW(cmdline) + 1) * sizeof(WCHAR));

  enum { EXECUTABLE, QUOTED_EXECUTABLE, BETWEEN_ARGS, ARG, QUOTED_ARG } state = EXECUTABLE;

  size_t i = 0;
  size_t beg = 0;
  size_t n_args = 0;

  if (cmdline[0] == '"') {
    i = 1;
    state = QUOTED_EXECUTABLE;
  }

  const size_t len = wcslen(cmdline);
  for (; i < len; ++i) {
    switch (state) {
      case EXECUTABLE: {
        if (is_wspace(cmdline[i])) {
          /*argv[n_args++] = WSTRView{.beg = beg, .end = i - 1, .source = cmdline};*/
          state = BETWEEN_ARGS;
        }
      } break;

      case QUOTED_EXECUTABLE: {
        if (cmdline[i] == '"') {
          /*argv[n_args++] = WSTRView{.beg = beg, .end = i - 1, .source = cmdline};*/
          state = BETWEEN_ARGS;
        }
      } break;

      case BETWEEN_ARGS: {
        if (!is_wspace(cmdline[i])) {
          beg = i;
          state = ARG;
        }
      } break;

      case ARG: {
        if (cmdline[i] == '"') {
          beg = i;
          state = QUOTED_ARG;
        }
      } break;

      case QUOTED_ARG: {
        // Looking for the terminating `"`
      } break;
    }
  }

  // EOF reached.
  switch (state) {
    // Reached EOF and in EXECUTABLE state -> there's no additional arguments other than the
    // exeutable.
    case EXECUTABLE: {
      *argc = 1;
      wcscpy_s(argv[0], 256, cmdline);
    } break;

    case ARG: {
      *argc = n_args;
      return argv;
    }

    default:
      return NULL;  //< unexpected state -> parsing error
  }

  return NULL;
}
