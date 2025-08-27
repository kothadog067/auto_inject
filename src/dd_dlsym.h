#pragma once

typedef enum {
  DD_DLSYM_NONE = 0,
  DD_DLSYM_DLSYM,
  DD_DLSYM_LIBC_DLSYM,
  DD_DLSYM_DL_ITERATE_PHDR,
} dd_dlsym_method_t;

void *dd_dlsym(const char *name, dd_dlsym_method_t *method);
const char *dd_dlsym_method_name(dd_dlsym_method_t method);
