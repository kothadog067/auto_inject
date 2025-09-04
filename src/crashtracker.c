#define _GNU_SOURCE
#include <dlfcn.h>
#include <errno.h>
#include <inttypes.h>
#include <signal.h>
#include <stdint.h>

#include <dd/dd_dlsym.h>
#include <dd/log.h>
#include <dd/telemetry.h>

const char *sigaction_symbol_name = "sigaction";

typedef int (*sigaction_func_t)(int, const struct sigaction *, struct sigaction *);

__attribute__((visibility("default"))) int
sigaction(int sig, const struct sigaction *act, struct sigaction *oldact) {
  static sigaction_func_t real_sigaction = NULL;
   if (!real_sigaction) {
    real_sigaction = (sigaction_func_t)(uintptr_t)dd_dlsym(RTLD_NEXT, "sigaction");
   }
  return real_sigaction(sig, act, oldact);
}

void crashtracker_init() {
}
