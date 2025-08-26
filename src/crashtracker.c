#define _GNU_SOURCE
#include <dd/log.h>
#include <dlfcn.h>
#include <elf.h>
#include <errno.h>
#include <inttypes.h>
#include <link.h>
#include <signal.h>
#include <stddef.h>
#include <stdint.h>
#include <string.h>
#include <sys/syscall.h>
#include <sys/wait.h>
#include <unistd.h>

#include "crashtracker_sigaction_fallback.h"

static const int mode = (int)(RTLD_NOW | RTLD_GLOBAL);

Dl_info info = {0};
extern __attribute__((weak)) void *dlsym(void *handle, const char *symbol);
extern __attribute__((weak)) void *__libc_dlsym(void *map, const char *name);
extern __attribute__((weak)) int
_dl_addr(const void *address, Dl_info *info, struct link_map **mapp, const ElfW(Sym) * *symbolp);
extern __attribute__((weak)) void *__libc_dlopen_mode(const char *__name, int __mode);

typedef int (*sigaction_func_t)(int, const struct sigaction *, struct sigaction *);

/**
 * @brief This function tries to find a symbol even when dlsym is not available
 *
 * @param name the symbol name to search for
 * @return NULL if not found, pointer to the symbol otherwise
 */
void *dd_dlsym(const char *name) {
  void *result = NULL;
  // if we have dlsym let's just use it and get over with it
  if (dlsym) {
    DD_LOG_DEBUG("trying dlsym");
    result = dlsym(RTLD_NEXT, name);
    return result;
  }

  // This fallback is based on a trick from Ryan O'neill's book Learning Linux Binary Analysis
  // (p179)
  // we're trying to get the name of the libc library (glibc, musl, etc.)
  // dladdr will determines whether the address specified (in __libc_dlsym) is located in one of the
  // shared objects loaded by the calling application.  If it is, then dladdr() returns information
  // about the shared object and symbol that overlaps addr.
  if (!__libc_dlsym) {
    // if we can't find __libc_dlsym we should bail
    DD_LOG_WARNING("We could not bind to __libc_dlsym");
    return result;
  }

  DD_LOG_DEBUG("found __libc_dlsym @ 0x%" PRIxPTR, (uintptr_t)__libc_dlsym);

  if (!_dl_addr) {
    // if we can't find _dl_addr we should bail
    DD_LOG_WARNING("We could not bind to _dl_addr");
    return result;
  }

  DD_LOG_DEBUG("found _dl_addr @ 0x%" PRIxPTR, (uintptr_t)_dl_addr);

  if (!__libc_dlopen_mode) {
    // if we can't find __libc_dlopen_mode we should bail
    DD_LOG_WARNING("We could not bind to __libc_dlopen_mode");
    return result;
  }
  DD_LOG_DEBUG("found __libc_dlopen_mode @ %p", (void *)(uintptr_t)__libc_dlopen_mode);

  struct link_map *map;

#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wpedantic"

  if (_dl_addr((void *)__libc_dlsym, &info, &map, NULL) && info.dli_fname) {
#pragma GCC diagnostic pop
    DD_LOG_DEBUG("found libc filename: %s", info.dli_fname);
    map = (struct link_map *)__libc_dlopen_mode(info.dli_fname, mode);
    result = (void *)__libc_dlsym(map, name);
    DD_LOG_DEBUG("found '%s' @ 0x%" PRIxPTR, name, (uintptr_t)result);
  }
  return result;
}

__attribute__((visibility("default"))) int
sigaction(int sig, const struct sigaction *act, struct sigaction *oldact) {
  static sigaction_func_t real_sigaction = NULL;
  if (!real_sigaction) {
    real_sigaction = (sigaction_func_t)(uintptr_t)dd_dlsym("sigaction");

    if (!real_sigaction) {
      DD_LOG_WARNING("Could not bind to real sigaction, using fallback");
      real_sigaction = crashtracker_sigaction_fallback;
    } else {
      DD_LOG_DEBUG("Bound to real sigaction @ 0x%" PRIxPTR, (uintptr_t)real_sigaction);
    }
  }

  return real_sigaction(sig, act, oldact);
}
