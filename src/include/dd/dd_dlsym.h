#pragma once

typedef enum {
  DD_DLSYM_NONE = 0,
  DD_DLSYM_DLSYM,
  DD_DLSYM_LIBC_DLSYM,
} dd_dlsym_method_t;

void *dd_dlsym(const char *name);
dd_dlsym_method_t dd_dlsym_method_used(void);
const char *dd_dlsym_method_used_name(void);
