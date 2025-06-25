#pragma once

#include <stdarg.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <string.h>

bool snprintf_safer(char *buf, size_t buf_size, const char *format, ...);

/**
 * @brief strncpy ensures that src is written to dest, including a null terminator
 *
 * @return strncpy_safer returns the number of characters written. This will always be strlen(src)
 * or 0.
 */
size_t strncpy_safer(char *dest, const char *src, size_t dest_size);
