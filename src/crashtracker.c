#define _GNU_SOURCE
#include <dlfcn.h>
#include <errno.h>
#include <signal.h>
#include <stddef.h>
#include <string.h>
#include <sys/syscall.h>
#include <sys/wait.h>
#include <unistd.h>

#include <dd/log.h>

#include "crashtracker_sigaction_fallback.h"

extern __attribute__((weak)) void *dlsym(void *handle, const char *symbol);

__attribute__((weak)) extern void *_dl_sym(void *handle, const char *name, void *who);

typedef int (*sigaction_func_t)(int, const struct sigaction *, struct sigaction *);

static int call_real_sigaction(int sig, const struct sigaction *act, struct sigaction *oldact) {
  static sigaction_func_t real_sigaction = NULL;

  if (!real_sigaction) {
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wpedantic"
    if (dlsym) {
      DD_LOG_INFO("trying dlsym");
      real_sigaction = (sigaction_func_t)dlsym(RTLD_NEXT, "sigaction");
    }

    if (!real_sigaction && _dl_sym) {
      DD_LOG_INFO("trying _dl_sym");
      real_sigaction =
          (sigaction_func_t)_dl_sym(RTLD_NEXT, "sigaction", __builtin_return_address(0));
      DD_LOG_INFO("end of __libc_dlsym");
    }

#pragma GCC diagnostic pop
    if (!real_sigaction) {
      DD_LOG_INFO("using real_sigaction_fallback");
      real_sigaction = crashtracker_sigaction_fallback;
    }
  }

  return real_sigaction(sig, act, oldact);
}

__attribute__((visibility("default"))) int
sigaction(int sig, const struct sigaction *act, struct sigaction *oldact) {
  return call_real_sigaction(sig, act, oldact);
}
