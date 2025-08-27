#define _GNU_SOURCE
#include <errno.h>
#include <inttypes.h>
#include <signal.h>
#include <stdint.h>

#include <dd/dd_dlsym.h>
#include <dd/log.h>
#include <dd/telemetry.h>

const char *sigaction_symbol_name = "sigaction";

typedef int (*sigaction_func_t)(int, const struct sigaction *, struct sigaction *);

int crashtracker_sigaction_fallback(
    int sig,
    const struct sigaction *act,
    struct sigaction *oldact
) {
  (void)sig;
  (void)act;
  (void)oldact;

  errno = ENOSYS;
  return -1;
}

static sigaction_func_t get_real_sigaction(dd_dlsym_method_t *method) {
  static sigaction_func_t real_sigaction = NULL;
  if (!real_sigaction) {
    real_sigaction = (sigaction_func_t)(uintptr_t)dd_dlsym(sigaction_symbol_name, method);

    if (!real_sigaction) {
      DD_LOG_WARNING("could not bind to real sigaction, using fallback");
      real_sigaction = crashtracker_sigaction_fallback;
    } else {
      DD_LOG_DEBUG("bound to real sigaction @ 0x%" PRIxPTR, (uintptr_t)real_sigaction);
    }
  }

  return real_sigaction;
}

static int call_real_sigaction(int sig, const struct sigaction *act, struct sigaction *oldact) {
  return get_real_sigaction(NULL)(sig, act, oldact);
}

__attribute__((visibility("default"))) int
sigaction(int sig, const struct sigaction *act, struct sigaction *oldact) {
  return call_real_sigaction(sig, act, oldact);
}

static void detect_anomalies() {
  // Test which method is used to find the sigaction symbol
  dd_dlsym_method_t method = DD_DLSYM_NONE;
  sigaction_func_t sigaction_ptr = get_real_sigaction(&method);

  if (sigaction_ptr == crashtracker_sigaction_fallback) {
    DD_LOG_WARNING(
        "could not find real sigaction using method %s, using fallback",
        dd_dlsym_method_name(method)
    );
    TELEMETRY_TAG(reason, "reason:sigaction_not_found_using_%s", dd_dlsym_method_name(method));
    TELEMETRY_INCR("inject.anomaly", reason);
    return;
  }

  DD_LOG_DEBUG("sigaction found, using method %s", dd_dlsym_method_name(method));

  if (method != DD_DLSYM_DLSYM) {
    TELEMETRY_TAG(reason, "reason:sigaction_found_using_%s", dd_dlsym_method_name(method));
    TELEMETRY_INCR("inject.anomaly", reason);
  }
}

void crashtracker_init() {
  detect_anomalies();
}
