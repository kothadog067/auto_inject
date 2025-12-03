/***
 *stdargv.c - standard & wildcard _setargv routine
 *
 *       Copyright (c) Microsoft Corporation. All rights reserved.
 *
 *Purpose:
 *       processes program command line, with or without wildcard expansion
 *
 *******************************************************************************/

/***
 *  Code copied and adapted from https://www.nuget.org/packages/Microsoft.Windows.SDK.CRTSource
 *  under the MIT license as per the website and the license file included in the
 *  package and reproduced below:
 *
 *  MIT License
 *
 *  Copyright (c) Microsoft Corporation.
 *
 *  Permission is hereby granted, free of charge, to any person obtaining a copy
 *  of this software and associated documentation files (the "Software"), to deal
 *  in the Software without restriction, including without limitation the rights
 *  to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 *  copies of the Software, and to permit persons to whom the Software is
 *  furnished to do so, subject to the following conditions:
 *
 *  The above copyright notice and this permission notice shall be included in all
 *  copies or substantial portions of the Software.
 *
 *  THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 *  IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 *  FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 *  AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 *  LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 *  OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 *  SOFTWARE
 *
 *******************************************************************************/

#include <stdbool.h>
#include <stddef.h>
#include <stdlib.h>
#include <windows.h>

#include "dd/log.h"

/***
 *static void parse_cmdline(cmdstart, argv, args, argument_count, character_count)
 *
 *Purpose:
 *       Parses the command line and sets up the argv[] array.
 *       On entry, cmdstart should point to the command line,
 *       argv should point to memory for the argv array, args
 *       points to memory to place the text of the arguments.
 *       If these are nullptr, then no storing (only counting)
 *       is done.  On exit, *argument_count has the number of
 *       arguments (plus one for a final nullptr argument),
 *       and *character_count has the number of bytes used in the buffer
 *       pointed to by args.
 *
 *Entry:
 *       wchar_t *cmdstart - pointer to command line of the form
 *           <progname><nul><args><nul>
 *       wchar_t **argv - where to build argv array; nullptr means don't
 *                       build array
 *       wchar_t *args - where to place argument text; nullptr means don't
 *                       store text
 *
 *Exit:
 *       no return value
 *       int *argument_count - returns number of argv entries created
 *       int *character_count - number of characters used in args buffer
 *
 *******************************************************************************/

static void parse_command_line(
    wchar_t *cmdstart,
    wchar_t **argv,
    wchar_t *args,
    size_t *argument_count,
    size_t *character_count
) {
  *character_count = 0;
  *argument_count = 1;  // We'll have at least the program name

  wchar_t c;
  int copy_character; /* 1 = copy char to *args */
  unsigned numslash;  /* num of backslashes seen */

  /* first scan the program name, copy it, and count the bytes */
  wchar_t *p = cmdstart;
  if (argv)
    *argv++ = args;

  // A quoted program name is handled here. The handling is much
  // simpler than for other arguments. Basically, whatever lies
  // between the leading double-quote and next one, or a terminal null
  // character is simply accepted. Fancier handling is not required
  // because the program name must be a legal NTFS/HPFS file name.
  // Note that the double-quote characters are not copied, nor do they
  // contribute to character_count.
  bool in_quotes = false;
  do {
    if (*p == '"') {
      in_quotes = !in_quotes;
      c = *p++;
      continue;
    }

    ++*character_count;
    if (args)
      *args++ = *p;

    c = *p++;

  } while (c != '\0' && (in_quotes || (c != ' ' && c != '\t')));

  if (c == '\0') {
    p--;
  } else {
    if (args)
      *(args - 1) = '\0';
  }

  in_quotes = false;

  // Loop on each argument
  for (;;) {
    if (*p) {
      while (*p == ' ' || *p == '\t')
        ++p;
    }

    if (*p == '\0')
      break;  // End of arguments

    // Scan an argument:
    if (argv)
      *argv++ = args;

    ++*argument_count;

    // Loop through scanning one argument:
    for (;;) {
      copy_character = 1;

      // Rules:
      // 2N     backslashes   + " ==> N backslashes and begin/end quote
      // 2N + 1 backslashes   + " ==> N backslashes + literal "
      // N      backslashes       ==> N backslashes
      numslash = 0;

      while (*p == '\\') {
        // Count number of backslashes for use below
        ++p;
        ++numslash;
      }

      if (*p == '"') {
        // if 2N backslashes before, start/end quote, otherwise
        // copy literally:
        if (numslash % 2 == 0) {
          if (in_quotes && p[1] == '"') {
            p++;  // Double quote inside quoted string
          } else {
            // Skip first quote char and copy second:
            copy_character = 0;  // Don't copy quote
            in_quotes = !in_quotes;
          }
        }

        numslash /= 2;
      }

      // Copy slashes:
      while (numslash--) {
        if (args)
          *args++ = '\\';
        ++*character_count;
      }

      // If at end of arg, break loop:
      if (*p == '\0' || (!in_quotes && (*p == ' ' || *p == '\t')))
        break;

      // Copy character into argument:
      if (copy_character) {
        if (args)
          *args++ = *p;
        ++*character_count;
      }

      ++p;
    }

    // Null-terminate the argument:
    if (args)
      *args++ = '\0';  // Terminate the string

    ++*character_count;
  }

  // We put one last argument in -- a null pointer:
  if (argv)
    *argv++ = NULL;

  ++*argument_count;
}

// Parses the command line and returns an argv array.
// Returns NULL on failure. Caller must free the returned buffer using free().
wchar_t **parse_command_line_to_argv(wchar_t *command_line, int *argc_out) {
  if (command_line == NULL || command_line[0] == L'\0') {
    return NULL;
  }

  if (argc_out == NULL) {
    return NULL;
  }

  // First pass: count arguments and characters needed
  size_t argument_count = 0;
  size_t character_count = 0;
  parse_command_line(command_line, NULL, NULL, &argument_count, &character_count);

  size_t argument_array_size = argument_count * sizeof(wchar_t *);
  size_t character_array_size = character_count * sizeof(wchar_t);

  size_t total_size = argument_array_size + character_array_size;
  unsigned char *buffer = calloc(1, total_size);
  if (buffer == NULL) {
    DD_LOG_ERROR("failed to allocate buffer for argv parsing");
    return NULL;
  }

  // Split buffer into argv array and character storage
  wchar_t **argv_w = (wchar_t **)buffer;
  wchar_t *args_w = (wchar_t *)(buffer + argument_array_size);

  // Second pass: parse and fill in the actual data
  parse_command_line(command_line, argv_w, args_w, &argument_count, &character_count);

  // Note: argument_count includes the final NULL pointer, so actual argc is argument_count - 1
  *argc_out = (int)(argument_count - 1);

  return argv_w;
}
