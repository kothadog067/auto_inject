#pragma once

#include <stdbool.h>
#include <stdlib.h>

#include <dd/attrs.h>

// private functions
void set_os_infos(const char *release_file);
void copy_value_trim_quotes(char *dest, size_t dest_size, const char *src);
void set_libc_real(const char *libc_version, bool is_glibc);
