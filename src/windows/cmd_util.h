#pragma once

#include <wchar.h>

/**
 * @brief Parses a command line string into an array of argument strings.
 *
 * This function takes a single command line string and splits it into
 * an array of arguments (similar to `argv` in `main`). It follows standard
 * Windows command line parsing rules (handling quotes, escapes, etc.).
 *
 * @param cmdline The command line string to parse.
 * @param argc A pointer to an integer that will receive the number of arguments parsed.
 *
 * @return
 *   Returns a pointer to an array of LPWSTR (wide strings). The array is NULL-terminated.
 *   The caller is **responsible** for freeing the memory allocated.
 *
 * @note
 *   This function is similar in behavior to `CommandLineToArgvW` from the Windows API,
 *   however we are restricted to functions exposed by `KERNEL32.dll`.
 */
wchar_t **cmdline_to_argv(wchar_t *cmdline, int *argc);
