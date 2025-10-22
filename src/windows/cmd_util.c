#include "cmd_util.h"
#include <stdbool.h>
#include <stdio.h>
#include <windows.h>

static size_t read_arg(wchar_t *cur, size_t len, size_t offset, wchar_t **argv, int *argc) {
  bool is_quoted_arg = false;
  if (cur[offset] == '"') {
    is_quoted_arg = true;
    offset++;
  }

  size_t i = offset;
  size_t j = offset;
  size_t n_backslash = 0;

  wchar_t *arg = cur;

  for (; i < len; ++i) {
    switch (arg[i]) {
      case ' ':
      case '\t': {
        if (!is_quoted_arg) {
          arg[j] = '\0';
          goto out_loop;
        }

        arg[j] = arg[i];
      } break;

      case '\\': {
        ++n_backslash;
      } break;

      case '"': {
        j -= n_backslash / 2;
        arg[j] = '"';
      } break;

      default: {
        arg[j] = arg[i];
      } break;
    }
  }

out_loop:
  argv[*argc] = cur + offset;
  *argc = *argc + 1;

  return i;
}

wchar_t **cmdline_to_argv(wchar_t *cmdline, int *argc) {
  size_t len = wcslen(cmdline);
  size_t totalSize = sizeof(wchar_t *) * 256 + sizeof(wchar_t) * len;
  wchar_t **argv = LocalAlloc(LMEM_FIXED, totalSize);

  argv[0] = lstrcpyW((wchar_t *)(argv + 256), cmdline);
  for (size_t i = 0; i < len;) {
    if (cmdline[i] == ' ' || cmdline[i] == '\t') {
      ++i;
      continue;
    }

    i = read_arg(argv[0], len, i, argv, argc);
  }

  argv[*argc] = NULL;
  return argv;
}
