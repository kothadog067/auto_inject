#pragma once

#include <stdarg.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <string.h>

bool snprintf_safer(char *buf, size_t buf_size, const char *format, ...);
bool strncpy_safer(char *dest, const char *src, size_t dest_size);
