#define _GNU_SOURCE
#include <fcntl.h>
#include <sched.h>
#include <signal.h>
#include <stdarg.h>
#include <stdbool.h>
#include <sys/wait.h>

#include <dd/configuration.h>
#include <dd/crashtracker.h>
#include <dd/inject.h>
#include <dd/log.h>
#include <dd/process.h>
#include <dd/runtime_id.h>
#include <dd/telemetry.h>

#define EXIT_CODE_FAILURE 125

#define INJECTOR_REEXEC_ENVAR "DD_INTERNAL_INJECTOR_REEXEC"

// The crash_receiver has a built-in 1-second timeout, after which it will exit.
#define REAP_RECEIVER_TIMEOUT_MS 1200
// Maximum time allowed to reap the process after sending SIGKILL
#define REAP_KILL_TIMEOUT_MS 500

extern __attribute__((weak)) int
sigaction(int sig, const struct sigaction *act, struct sigaction *oldact);

static bool reexec_ready = false;

// Static stack to remain async-signal-safe
#define STACK_SIZE (64 * 1024)
static char receiver_stack[STACK_SIZE];

static bool handlers_enabled = false;
static struct sigaction orig_handlers[_NSIG] = {0};

// Exec the crash receiver process
static int crash_receiver_main(void *arg) {
  int sig = (int)(intptr_t)arg;  // Retrieve the signal number

  char sig_str[32] = {0};
  snprintf(sig_str, sizeof(sig_str), "%d", sig);

  // Redirect stdin, stdout, stderr to /dev/null to avoid any output
  int devnull = open("/dev/null", O_RDWR);
  if (devnull >= STDIN_FILENO) {
    dup2(devnull, STDIN_FILENO);
    dup2(devnull, STDOUT_FILENO);
    dup2(devnull, STDERR_FILENO);

    // open() always returns the lowest available fd, which may be 0, 1, or 2 if one of them was
    // closed. In that case no extra fd is leaked.
    // If open() returns > STDERR_FILENO (=2), close it after dup2() to avoid leaking an unused
    // descriptor.
    if (devnull > STDERR_FILENO) {
      close(devnull);
    }
  }

  char *path = (char *)PROCESS_PATH;
  char *args[] = {
      path,
      (char *)CRASH_RECEIVER_PROCESS_CMD,
      (char *)sig_str,
      (char *)get_runtime_id(),
      (char *)crashtracker_get_stage_name(),
      NULL,
  };

  execv(path, args);
  _exit(EXIT_CODE_FAILURE);  // Exit if execv fails
}

// Reap child in a non-blocking way (waitpid with WNOHANG), inspired by libdatadog
// reap_child_non_blocking function. Goal: avoid zombie processes, but kill the child after a
// timeout to prevent blocking the main process for too long.
void reap_child_non_blocking(pid_t pid, int timeout_ms, bool kill_process) {
  struct timespec start;
  clock_gettime(CLOCK_MONOTONIC, &start);

  while (1) {
    int status;
    pid_t ret = waitpid(pid, &status, WNOHANG);
    if (ret != 0) {  // Process exited or error
      return;
    }

    // Process still alive
    struct timespec now;
    clock_gettime(CLOCK_MONOTONIC, &now);
    long elapsed_ms =
        (now.tv_sec - start.tv_sec) * 1000L + (now.tv_nsec - start.tv_nsec) / 1000000L;
    if (elapsed_ms >= timeout_ms) {
      // Timeout reached, kill the process
      if (kill_process) {
        kill(pid, SIGKILL);
        reap_child_non_blocking(pid, REAP_KILL_TIMEOUT_MS, false);
      }
      return;
    }
  }
}

static void spawn_crash_receiver(int sig) {
  // Use clone instead of fork to avoid triggering atfork handlers.
  void *stack_top = receiver_stack + STACK_SIZE;
  int pid = clone(crash_receiver_main, stack_top, SIGCHLD, (void *)(intptr_t)sig);
  if (pid > 0) {
    // Try to reap the child to avoid leaving a zombie process, up to REAP_RECEIVER_TIMEOUT_MS
    // then kill it if still alive
    reap_child_non_blocking(pid, REAP_RECEIVER_TIMEOUT_MS, true);
  }
}

static void reexec_process() {
  if (!reexec_ready) {
    return;
  }

  char *main_exec_path = process_main_exec_path();
  args_t *args = process_get_args();
  if (!main_exec_path || !args) {
    return;
  }

  execv(main_exec_path, args->argv);
}

static void crash_handler(int sig, siginfo_t *info, void *context) {
  (void)context;
  (void)info;

  // Defensive: ensure we report only once per process.
  // While a signal handler runs, by default, its signal is blocked, so the same signal
  // cannot re-enter in parallel. However, different signals may still
  // invoke our handler concurrently.
  // In our case, this potential race is benign.
  static bool already_spawned = false;
  if (!already_spawned) {
    already_spawned = true;
    spawn_crash_receiver(sig);
  }

  // If the crash occurred in the injector, try to re-execute the process while disabling the
  // injector. If re-exec fails, execute the original handler
  reexec_process();

  // Call original handler
  // The logic here is a copy of the libdatadog code at
  // https://github.com/DataDog/libdatadog/blob/256abe2c15bebd7ba122711a748032fc334e4444/datadog-crashtracker/src/collector/signal_handler_manager.rs#L91
  struct sigaction orig = orig_handlers[sig];

  if (orig.sa_handler == SIG_DFL) {
    if (sigaction(sig, &orig, NULL) != 0) {
      _exit(EXIT_CODE_FAILURE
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
  DD_STAGE(CRASH_TRACKER_INIT);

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
  DD_STAGE(CRASH_TRACKER_UNINSTALL);

  if (!handlers_enabled) {
    DD_LOG_INFO("crash tracker is not installed, skipping uninstall");
    return;
  }

  uninstall_crash_handler(SIGSEGV);
  uninstall_crash_handler(SIGABRT);
  uninstall_crash_handler(SIGBUS);

  handlers_enabled = false;

  crashtracker_disallow_reexec();

  DD_LOG_INFO("crash tracker uninstalled");
}

void crashtracker_allow_reexec() {
  if (!handlers_enabled || !config_should_crashtracker_reexec()) {
    return;
  }

  // Used to bail out of the init sequence if the process is being re-executed by the crash tracker
  setenv(INJECTOR_REEXEC_ENVAR, "1", 1);
  reexec_ready = true;
}

void crashtracker_disallow_reexec() {
  reexec_ready = false;
  unsetenv(INJECTOR_REEXEC_ENVAR);
}

bool crashtracker_is_reexec() {
  return getenv(INJECTOR_REEXEC_ENVAR) != NULL;
}
