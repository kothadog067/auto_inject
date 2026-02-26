#include <stddef.h>
#include <string.h>
#include <unistd.h>

#include "mock_confstr.h"

char global_mocked_libc_version[] = "glibc 2.17";

void set_global_conf_glibc_string(const char *glibc_str) {
    strncpy(global_mocked_libc_version, glibc_str, sizeof(global_mocked_libc_version));
}

void set_global_conf_musl() {
    global_mocked_libc_version[0] = '\0';
}

size_t confstr(int name, char *buf, size_t len) {
    if ( name == _CS_GNU_LIBC_VERSION ) { 
        strncpy(buf, global_mocked_libc_version, len);
        return (size_t) strlen(global_mocked_libc_version);
    } else {
        return 0;
    }
}
