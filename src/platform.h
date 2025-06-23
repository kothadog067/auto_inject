#pragma once

#include <stdbool.h>
#include <stdlib.h>

#include <dd/attrs.h>

STATIC_UNLESS_TESTS void set_os_infos(const char *release_file);
STATIC_UNLESS_TESTS void copy_value_trim_quotes(char *dest, size_t dest_size, const char *src);
STATIC_UNLESS_TESTS void set_libc_real(const char *libc_version, bool is_glibc);
