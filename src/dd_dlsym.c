#define _GNU_SOURCE
#include <dlfcn.h>
#include <elf.h>
#include <inttypes.h>
#include <link.h>
#include <string.h>

#include <dd/dd_dlsym.h>
#include <dd/log.h>

static const int mode = (int)(RTLD_NOW | RTLD_GLOBAL);

Dl_info libc_info = {0};
extern __attribute__((weak)) void *dlsym(void *handle, const char *symbol);
extern __attribute__((weak)) void *__libc_dlsym(void *map, const char *name);
extern __attribute__((weak)) int
_dl_addr(const void *address, Dl_info *info, struct link_map **mapp, const ElfW(Sym) * *symbolp);
extern __attribute__((weak)) void *__libc_dlopen_mode(const char *__name, int __mode);

static const char *dd_dlsym_method_names[] = {
    "none",
    "dlsym",
    "libc_dlsym",
};

// Use dlsym directly if available
bool try_dlsym(void **result, const char *name) {
  if (!dlsym) {
    DD_LOG_WARNING("dlsym is not available");
    return false;
  }

  *result = dlsym(RTLD_NEXT, name);
  return true;
}

// This fallback is based on a trick from Ryan O'neill's book Learning Linux Binary Analysis
// (p179)
// we're trying to get the name of the libc library (glibc, musl, etc.)
// dladdr will determines whether the address specified (in __libc_dlsym) is located in one of the
// shared objects loaded by the calling application.  If it is, then dladdr() returns information
// about the shared object and symbol that overlaps addr.
bool try_libc_dlsym(void **result, const char *name) {
  if (!__libc_dlsym) {
    // if we can't find __libc_dlsym we should bail
    DD_LOG_WARNING("__libc_dlsym is not available");
    return false;
  }

  DD_LOG_DEBUG("found __libc_dlsym @ 0x%" PRIxPTR, (uintptr_t)__libc_dlsym);

  if (!_dl_addr) {
    // if we can't find _dl_addr we should bail
    DD_LOG_WARNING("_dl_addr is not available");
    return false;
  }

  DD_LOG_DEBUG("found _dl_addr @ 0x%" PRIxPTR, (uintptr_t)_dl_addr);

  if (!__libc_dlopen_mode) {
    // if we can't find __libc_dlopen_mode we should bail
    DD_LOG_WARNING("__libc_dlopen_mode is not available");
    return false;
  }
  DD_LOG_DEBUG("found __libc_dlopen_mode @ %p", (void *)(uintptr_t)__libc_dlopen_mode);

  struct link_map *map;

#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wpedantic"
  if (_dl_addr((void *)__libc_dlsym, &libc_info, &map, NULL) && libc_info.dli_fname) {
#pragma GCC diagnostic pop
    DD_LOG_DEBUG("found libc filename: %s", libc_info.dli_fname);
    map = (struct link_map *)__libc_dlopen_mode(libc_info.dli_fname, mode);
    *result = (void *)__libc_dlsym(map, name);
    DD_LOG_DEBUG("found '%s' @ 0x%" PRIxPTR, name, (uintptr_t)*result);
  }

  return true;
}

/**
 * @brief This function tries to find a symbol even when dlsym is not available
 *
 * @param name the symbol name to search for
 * @param method used to return the method used to find the symbol
 * @return NULL if not found, pointer to the symbol otherwise
 */
void *dd_dlsym(const char *name, dd_dlsym_method_t *method) {
  void *result = NULL;
  if (method) {
    *method = DD_DLSYM_NONE;
  }

  if (try_dlsym(&result, name)) {
    if (method) {
      *method = DD_DLSYM_DLSYM;
    }
    return result;
  }

  if (try_libc_dlsym(&result, name)) {
    if (method) {
      *method = DD_DLSYM_LIBC_DLSYM;
    }
    return result;
  }

  return result;
}

const char *dd_dlsym_method_name(dd_dlsym_method_t method) {
  return dd_dlsym_method_names[method];
}
