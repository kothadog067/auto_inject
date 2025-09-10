#define _GNU_SOURCE
#include <signal.h>
#include <stdbool.h>

#include <dd/configuration.h>
#include <dd/log.h>
#include <dd/telemetry.h>

#define EXIT_CODE_SIGACTION_FAILED 125

extern __attribute__((weak)) int
sigaction(int sig, const struct sigaction *act, struct sigaction *oldact);

static bool handlers_enabled = false;
static struct sigaction orig_handlers[_NSIG] = {0};

static void spawn_crash_receiver(int sig) {
  // Not async-signal-safe, but what can we do?
  DD_LOG_DEBUG("Crash detected for signal %d", sig);
}

static void crash_handler(int sig, siginfo_t *info, void *context) {
  (void)context;
  (void)info;

  // Defensive: report only once per process
  static bool already_spawned = false;
  if (!already_spawned) {
    already_spawned = true;
    spawn_crash_receiver(sig);
  }

  // Call original handler
  // The logic here is a copy of the libdatadog code at
  // https://github.com/DataDog/libdatadog/blob/256abe2c15bebd7ba122711a748032fc334e4444/datadog-crashtracker/src/collector/signal_handler_manager.rs#L91
  struct sigaction orig = orig_handlers[sig];

  if (orig.sa_handler == SIG_DFL) {
    if (sigaction(sig, &orig, NULL) != 0) {
      _exit(
          EXIT_CODE_SIGACTION_FAILED
      );  // If sigaction fails here, we exit, as libdatadog does in the same situation
    }
    raise(sig);
    return;
  }

  if (orig.sa_handler == SIG_IGN) {
    return;
  }
  if (orig.sa_flags & SA_SIGINFO) {
    orig.sa_sigaction(sig, info, context);
    return;
  }
  orig.sa_handler(sig);
}

static bool is_injector_crash_handler(int sig) {
  struct sigaction current;
  if (sigaction(sig, NULL, &current) != 0) {
    DD_LOG_WARNING("sigaction(%d) check failed", sig);
    return false;
  }
  if (!(current.sa_flags & SA_SIGINFO) || current.sa_sigaction != crash_handler) {
    DD_LOG_WARNING("the real handler for signal %d is not our crash handler", sig);
    return false;
  }

  return true;
}

static bool is_default_handler(int sig) {
  struct sigaction current;
  if (sigaction(sig, NULL, &current) != 0) {
    DD_LOG_WARNING("sigaction(%d) check failed, skipping crash tracker", sig);
    return false;
  }
  if (current.sa_handler != SIG_DFL) {
    DD_LOG_WARNING("there is already a handler for signal %d, skipping crash tracker", sig);
    return false;
  }

  return true;
}

static void install_crash_handler(int sig) {
  // Defensive: this should not happen since we are preloaded.
  if (!is_default_handler(sig)) {
    TELEMETRY_TAG(reason, "reason:not_default_handler_%d", sig);
    TELEMETRY_INCR("inject.anomaly", reason);
    return;
  }

  // Set SA_SIGINFO to get more information about the crash and to chain to the original handler
  struct sigaction sa = {.sa_sigaction = crash_handler, .sa_flags = SA_SIGINFO};
  sigemptyset(&sa.sa_mask);
  if (sigaction(sig, &sa, &orig_handlers[sig]) != 0) {
    DD_LOG_WARNING("installing our crash handler for signal %d failed", sig);
  }
}

static void uninstall_crash_handler(int sig) {
  if (!is_injector_crash_handler(sig)) {
    TELEMETRY_TAG(reason, "reason:not_injector_crash_handler_%d", sig);
    TELEMETRY_INCR("inject.anomaly", reason);
    return;
  }

  if (sigaction(sig, &orig_handlers[sig], NULL) != 0) {
    DD_LOG_WARNING("uninstalling our crash handler for signal %d failed", sig);
  }
}

void crashtracker_init() {
  if (!config_is_crashtracker_enabled()) {
    DD_LOG_INFO("crash tracker is disabled, skipping");
    return;
  }

  if (!sigaction) {
    DD_LOG_WARNING("sigaction is not available, skipping crash tracker");
    return;
  }

  // Install our crash handler for SIGSEGV, SIGABRT, SIGBUS
  install_crash_handler(SIGSEGV);
  install_crash_handler(SIGABRT);
  install_crash_handler(SIGBUS);

  handlers_enabled = true;
  DD_LOG_INFO("crash tracker installed");
}

void crashtracker_uninstall() {
  if (!handlers_enabled) {
    DD_LOG_INFO("crash tracker is not installed, skipping uninstall");
    return;
  }

  uninstall_crash_handler(SIGSEGV);
  uninstall_crash_handler(SIGABRT);
  uninstall_crash_handler(SIGBUS);

  handlers_enabled = false;
  DD_LOG_INFO("crash tracker uninstalled");
}
