#pragma once

#include <stdarg.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <string.h>
#include <wchar.h>

bool snprintf_safer_va(char *buf, size_t buf_size, const char *format, va_list args);
bool snprintf_safer(char *buf, size_t buf_size, const char *format, ...);
bool strncpy_safer(char *dest, const char *src, size_t dest_size);

/**
 * @brief Checks if two strings are equal.
 *
 * @param str1 The first string.
 * @param str2 The second string.
 * @return true if the strings are equal, false otherwise.
 */
bool str_equal(const char *str1, const char *str2);

/**
 * @brief Removes a substring from a string.
 *
 * The function modifies the original string in place.
 *
 * @param str The string to remove the substring from.
 * @param sub The substring to remove.
 */
void str_remove(char *str, const char *sub);

/**
 * @brief wchar_to_utf8 converts a wide-character (wchar_t) string to a standard C (char) string
 * using UTF-8 encoding.
 */
char *wchar_to_utf8(wchar_t *wstr);

/**
 * TBD
 */
bool wchar_to_utf8_buf(const wchar_t *wstr, char *buf, size_t buf_count);

/**
 * @brief utf8_to_wchar_buf converts a standard C (char) string to a wide-character (wchar_t)
 * string. Returns true if successful, false otherwise.
 */
bool utf8_to_wchar_buf(const char *str, wchar_t *buf, size_t buf_size);

/**
 * @brief Check if a c-string is empty
 *
 * @param cstr The c-string to assess.
 * @return `true` if it is empty, `else` otherwise.
 */
static inline bool str_empty(const char *cstr) {
  return cstr == NULL || cstr[0] == '\0';
}

/**
 * @brief Gets the basename of a path.
 *
 * @param path The path to get the basename of.
 * @return The basename of the path, or NULL if an error occurred.
 */
const char *path_basename(const char *path);

/**
 * @brief Checks if a string ends with a given suffix (case-insensitive).
 *
 * @param str The string to check.
 * @param suffix The suffix to look for.
 * @return true if str ends with suffix (case-insensitive), false otherwise.
 */
bool str_ends_with_icase(const char *str, const char *suffix);
