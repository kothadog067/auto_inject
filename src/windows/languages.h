#pragma once

#include <stdbool.h>

// Function declarations
char *language_package_path(
    char *package_path,
    const char *package_name,
    const char *package_canary_file
);

#define ARRAY_LENGTH(a) (sizeof(a) / sizeof(a[0]))
