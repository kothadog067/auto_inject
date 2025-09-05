#define _GNU_SOURCE
#include <dlfcn.h>
#include <elf.h>
#include <inttypes.h>
#include <link.h>
#include <string.h>

#include <dd/dd_dlsym.h>
#include <dd/log.h>
#include <dd/telemetry.h>

dd_dlsym_method_t dlsym_method = DD_DLSYM_NONE;
static typeof(&dlsym) dlsym_proxy = NULL;

Dl_info libc_info = {0};
extern __attribute__((weak)) void *dlsym(void *handle, const char *symbol);
extern __attribute__((weak)) void *__libc_dlsym(void *map, const char *name);
extern __attribute__((weak)) int
_dl_addr(const void *address, Dl_info *info, struct link_map **mapp, const ElfW(Sym) * *symbolp);
extern __attribute__((weak)) void *__libc_dlopen_mode(const char *__name, int __mode);

static const char *dd_dlsym_method_names[] = {FOREACH_DD_DLSYM_METHOD(GENERATE_STRING)};

void *
no_dlsym_proxy(void *handle __attribute__((unused)), const char *symbol __attribute__((unused))) {
  return NULL;
}

// This fallback is based on a trick from Ryan O'neill's book Learning Linux Binary Analysis
// (p179)
// we're trying to get the name of the libc library (glibc, musl, etc.)
// dladdr will determines whether the address specified (in __libc_dlsym) is located in one of the
// shared objects loaded by the calling application.  If it is, then dladdr() returns information
// about the shared object and symbol that overlaps addr.
void *libc_dlsym_proxy(void *handle, const char *symbol) {
  void *symbol_ptr = NULL;
  if (!__libc_dlsym) {
    // if we can't find __libc_dlsym we should bail
    DD_LOG_WARNING("__libc_dlsym is not available");
    goto done;
  }

  DD_LOG_DEBUG("found __libc_dlsym @ 0x%" PRIxPTR, (uintptr_t)__libc_dlsym);

  if (!_dl_addr) {
    // if we can't find _dl_addr we should bail
    DD_LOG_WARNING("_dl_addr is not available");
    goto done;
  }

  DD_LOG_DEBUG("found _dl_addr @ 0x%" PRIxPTR, (uintptr_t)_dl_addr);

  if (!__libc_dlopen_mode) {
    // if we can't find __libc_dlopen_mode we should bail
    DD_LOG_WARNING("__libc_dlopen_mode is not available");
    goto done;
  }
  DD_LOG_DEBUG("found __libc_dlopen_mode @ %p", (void *)(uintptr_t)__libc_dlopen_mode);

  struct link_map *map;

  if (_dl_addr((void *)(uintptr_t)__libc_dlsym, &libc_info, &map, NULL) && libc_info.dli_fname) {
    DD_LOG_DEBUG("found libc filename: %s", libc_info.dli_fname);
    map = (struct link_map *)__libc_dlopen_mode(libc_info.dli_fname, (RTLD_NOW | RTLD_GLOBAL));

    // FIXME: "handle ? handle : map" makes the app crash
    (void)handle;
    symbol_ptr = (void *)__libc_dlsym(map, symbol);

    DD_LOG_DEBUG("found '%s' @ 0x%" PRIxPTR, symbol, (uintptr_t)symbol_ptr);
  }

done:
  return symbol_ptr;
}

void resolve_dlsym_proxy(void) {
  if (dlsym) {
    dlsym_proxy = dlsym;
    dlsym_method = DD_DLSYM_DLSYM;
    goto done;
  }

  // make sure __libc_dlsym prerequisites are available.
  if (__libc_dlsym && _dl_addr && __libc_dlopen_mode) {
    dlsym_proxy = libc_dlsym_proxy;
    dlsym_method = DD_DLSYM_LIBC_DLSYM;
    goto done;
  }

  dlsym_proxy = no_dlsym_proxy;
  dlsym_method = DD_DLSYM_NOT_FOUND;
  TELEMETRY_TAG(reason, "reason:could_not_resolve_dlsym_and___libc_dlsym");
  TELEMETRY_INCR("inject.inject_error", reason);
done:
  DD_LOG_DEBUG("using '%s' for dlsym", dd_dlsym_method_used_name());
}

dd_dlsym_method_t dd_dlsym_method_used(void) {
  return dlsym_method;
}

const char *dd_dlsym_method_used_name(void) {
  return dd_dlsym_method_names[dd_dlsym_method_used()];
}

void *dd_dlsym(void *handle, const char *symbol) {
  if (!dlsym_proxy) {
    resolve_dlsym_proxy();
  }
  return dlsym_proxy(handle, symbol);
}
