#include "cmd_util.h"
#include <stdbool.h>
#include <stdio.h>
#include <windows.h>

// From <https://daviddeley.com/autohotkey/parameters/parameters.htm#WINARGV>
//
// Rules:
//   1. Parameters are always separated by a space or tab (multiple spaces/tabs OK)
//   2. If the parameter does not contain any spaces, tabs, or double quotes, then all the
//   characters in the parameter are accepted as is (there is no need to enclose the parameter in
//   double quotes).
//   3. Enclose spaces and tabs in a double quoted part
//   4. A double quoted part can be anywhere within a parameter
//   5. 2n backslashes followed by a " produce n backslashes + start/end double quoted part
//   6. 2n+1 backslashes followed by a " produce n backslashes + a literal quotation mark
//   7. n backslashes not followed by a quotation mark produce n backslashes
//   8. undocumented rules regarding double quotes:
//        - Prior to 2008:
//           * A " outside a double quoted block starts a double quoted block
//           * A " inside a double quoted block ends the double quoted block
//           * If a closing " is followed immediately by another ", the 2nd " is accepted literally
//           and added to the parameter.
//        - Post 2008:
//           * Outside a double quoted block a " starts a double quoted block.
//           * Inside a double quoted block a " followed by a different character (not another ")
//           ends the double quoted block.
//           * Inside a double quoted block a " followed immediately by another " (i.e. "") causes a
//           single " to be added to the output, and the double quoted block continues.

// TODO:
//  case to support: \\\\\"hello"?
// `"` NOT following `\` are deleted
//
//   if (s[i] == '"' && n_backslashes != 0)
//     if (n_backslashes %
//   if (is_quoted_arg && s[i] == '"' && s[i - 1] != '"') -> return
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
          goto exit_loop;
        }

        arg[j++] = arg[i];
      } break;

      case '\\': {
        ++n_backslash;
        arg[j++] = arg[i];
      } break;

      case '"': {
        j -= n_backslash / 2;

        if (is_quoted_arg) {
          goto exit_loop;
        }

        n_backslash = 0;

        arg[j++] = '"';
      } break;

      default: {
        arg[j++] = arg[i];
      } break;
    }
  }

exit_loop:
  arg[j] = '\0';
  ++i;

  argv[*argc] = cur + offset;
  *argc = *argc + 1;

  return i;
}

wchar_t **cmdline_to_argv(wchar_t *cmdline, int *argc) {
  if (cmdline == NULL || argc == NULL)
    return NULL;

  const size_t len = wcslen(cmdline);
  const size_t totalSize = sizeof(wchar_t *) * 256 + sizeof(wchar_t) * len + 1;
  wchar_t **argv = LocalAlloc(LMEM_FIXED, totalSize);

  wchar_t *buffer = lstrcpyW((wchar_t *)(argv + 256), cmdline);

  /*wchar_t *buffer = (wchar_t *)(argv + 256);*/
  /*errno_t err = memcpy_s((void *)buffer, len, (void *)cmdline, len);*/

  *argc = 0;
  for (size_t i = 0; i < len && *argc < 255;) {
    if (buffer[i] == ' ' || buffer[i] == '\t') {
      ++i;
      continue;
    }

    i = read_arg(buffer, len, i, argv, argc);
  }

  argv[*argc] = NULL;
  return argv;
}
