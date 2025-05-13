#pragma once

#include <stdlib.h>

#include <dd/attrs.h>

STATIC_UNLESS_TESTS void set_os_infos(const char *release_file);
STATIC_UNLESS_TESTS void copy_value_trim_quotes(char *dest, size_t dest_size, const char *src);
