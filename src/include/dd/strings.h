#pragma once

#include <stdarg.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <string.h>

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
