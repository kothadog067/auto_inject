#define _GNU_SOURCE
#include <dlfcn.h>
#include <sys/syscall.h>
#include <sys/wait.h>
#include <unistd.h>

extern __attribute__((weak)) void *dlsym(void *handle, const char *symbol);

typedef int (*sigaction_func_t)(int, const struct sigaction *, struct sigaction *);

static int real_sigaction_fallback(int sig, const struct sigaction *act, struct sigaction *oldact) {
  return (int)syscall(SYS_rt_sigaction, sig, act, oldact, sizeof(sigset_t));
}

static int call_real_sigaction(int sig, const struct sigaction *act, struct sigaction *oldact) {
  static sigaction_func_t real_sigaction = NULL;

  if (!real_sigaction) {
    if (dlsym) {
#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wpedantic"
      real_sigaction = (sigaction_func_t)dlsym(RTLD_NEXT, "sigaction");
#pragma GCC diagnostic pop
    }

    if (!real_sigaction) {
      real_sigaction = real_sigaction_fallback;
    }
  }

  return real_sigaction(sig, act, oldact);
}

__attribute__((visibility("default"))) int
sigaction(int sig, const struct sigaction *act, struct sigaction *oldact) {
  return call_real_sigaction(sig, act, oldact);
}
