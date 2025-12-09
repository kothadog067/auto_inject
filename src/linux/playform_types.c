#include <dd/platform_types.h>

// Generate string table
const char *platform_libc_flavor_str[] = {
#define X(name, str) [name] = str,
    LIBC_LIST
#undef X
};
