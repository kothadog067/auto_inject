#define _GNU_SOURCE
#include <fcntl.h>
#include <poll.h>
#include <sched.h>
#include <signal.h>
#include <stdarg.h>
#include <stdbool.h>
#include <sys/wait.h>

#include <dd/backtrace.h>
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
#define REAP_COLLECTOR_TIMEOUT_MS 500
// Maximum time allowed to reap the process after sending SIGKILL
#define REAP_KILL_TIMEOUT_MS 500
#define REAP_WAIT_INTERVAL_MS 100

#define MAX_COLLECTOR_WRITE_RETRIES 10

extern __attribute__((weak)) int
sigaction(int sig, const struct sigaction *act, struct sigaction *oldact);

static bool reexec_ready = false;

// Static stack to remain async-signal-safe
#define STACK_SIZE (64 * 1024)
static char clone_stack[STACK_SIZE] = {0};

static bool handlers_enabled = false;
static struct sigaction orig_handlers[_NSIG] = {0};

// Backtrace
#define BACKTRACE_LEVELS 16
#define BACKTRACE_ADDR_LEN 19  // 18 bytes per address max (without '\0')
#define BACKTRACE_BUF_SIZE (BACKTRACE_LEVELS * (BACKTRACE_ADDR_LEN + 1))  // +1 for ',' or '\0'

typedef struct {
  int sig;
  ucontext_t *ucontext;
  int pipe_read;
  int pipe_write;
} crash_context_t;

static size_t serialize_backtrace(ucontext_t *ucontext, char *buffer, size_t buffer_size) {
  static void *addrs[BACKTRACE_LEVELS] = {0};
  int addrs_size = backtrace_from_ucontext(addrs, BACKTRACE_LEVELS, ucontext);
  size_t written = 0;
  for (int i = 0; i < addrs_size; i++) {
    if (written > buffer_size - BACKTRACE_ADDR_LEN) {
      break;
    }
    if (i > 0) {
      buffer[written++] = ',';
    }
    int ret = snprintf(
        buffer + written, buffer_size - written, "0x%016" PRIxPTR, (uintptr_t)addrs[i]
    );  // Not async-signal-safe, but should be fine here
    written += (ret > 0) ? (size_t)ret : 0;
  }

  return written;
}

static void sanitize_clone() {
  // Reset the signal handlers to the default ones
  struct sigaction sa = {0};
  sa.sa_handler = SIG_DFL;
  sigemptyset(&sa.sa_mask);
  sigaction(SIGSEGV, &sa, NULL);
  sigaction(SIGBUS, &sa, NULL);
  sigaction(SIGABRT, &sa, NULL);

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
}

// Exec the crash receiver process
static int crash_receiver_main(void *arg) {
  if (!arg) {
    _exit(EXIT_CODE_FAILURE);
  }

  sanitize_clone();
  crash_context_t *crash_ctx = (crash_context_t *)arg;

  if (crash_ctx->pipe_write >= 0) {
    close(crash_ctx->pipe_write);
  }

  // Redirect stdin to the read-end of the pipe
  if (crash_ctx->pipe_read != STDIN_FILENO) {
    dup2(crash_ctx->pipe_read, STDIN_FILENO);
    close(crash_ctx->pipe_read);
  }

  char sig_str[21] = {0};
  snprintf(
      sig_str, sizeof(sig_str), "%d", crash_ctx->sig
  );  // Not async-signal-safe, but should be fine here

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

// Collect the backtrace and write it to the pipe
static int crash_collector_main(void *arg) {
  if (!arg) {
    _exit(EXIT_CODE_FAILURE);
  }

  static char backtrace_buffer[BACKTRACE_BUF_SIZE] = {0};

  sanitize_clone();
  crash_context_t *crash_ctx = (crash_context_t *)arg;

  if (crash_ctx->pipe_read >= 0) {
    close(crash_ctx->pipe_read);
  }

  size_t len = serialize_backtrace(crash_ctx->ucontext, backtrace_buffer, sizeof(backtrace_buffer));
  size_t off = 0;
  int retries = 0;
  while (off < len) {
    ssize_t bytes_written = write(crash_ctx->pipe_write, backtrace_buffer + off, len - off);
    if (bytes_written <= 0) {
      if (bytes_written == -1 && errno == EINTR && retries < MAX_COLLECTOR_WRITE_RETRIES) {
        retries++;
        continue;
      }
      break;
    }
    off += (size_t)bytes_written;
  }

  close(crash_ctx->pipe_write);
  _exit(0);
}

// A naive async-signal-safe function to replace usleep(), but with milliseconds precision.
// Similar implementation existed in libcurl
// (https://github.com/curl/curl/blob/a9f8fe28481fef7c28d85b4a12a3a35521408eaf/lib/select.c#L94)
void ms_sleep(int timeout_ms) {
  if (timeout_ms <= 0) {
    return;
  }
  poll(NULL, 0, timeout_ms);
}

// Reap child in a non-blocking way (waitpid with WNOHANG), inspired by libdatadog
// reap_child_non_blocking function. Goal: avoid zombie processes, but kill the child after a
// timeout to prevent blocking the main process for too long.
void reap_or_kill(pid_t pid, int timeout_ms, bool kill_process) {
  struct timespec start;
  clock_gettime(CLOCK_MONOTONIC, &start);

  while (1) {
    int status;
    pid_t ret = waitpid(pid, &status, WNOHANG);
    if (ret != 0) {  // Process exited or error
      return;
    }

    ms_sleep(REAP_WAIT_INTERVAL_MS);

    // Process still alive
    struct timespec now;
    clock_gettime(CLOCK_MONOTONIC, &now);
    long elapsed_ms =
        (now.tv_sec - start.tv_sec) * 1000L + (now.tv_nsec - start.tv_nsec) / 1000000L;
    if (elapsed_ms >= timeout_ms) {
      // Timeout reached, kill the process
      if (kill_process) {
        kill(pid, SIGKILL);
        reap_or_kill(pid, REAP_KILL_TIMEOUT_MS, false);
      }
      return;
    }
  }
}

static void collect_crash(int sig, void *context) {
  int p[2];
  if (pipe(p) != 0) {
    return;
  }

  crash_context_t crash_ctx = {
      .sig = sig,
      .ucontext = (ucontext_t *)context,
      .pipe_read = p[0],
      .pipe_write = p[1],
  };

  pid_t receiver_pid = 0;
  pid_t collector_pid = 0;

  // Spawn the receiver
  receiver_pid = clone(crash_receiver_main, clone_stack + STACK_SIZE, SIGCHLD, &crash_ctx);

  // If we successfully spawned the receiver, spawn the collector
  if (receiver_pid > 0) {
    // Spawn the collector
    collector_pid = clone(crash_collector_main, clone_stack + STACK_SIZE, SIGCHLD, &crash_ctx);
  }

  close(crash_ctx.pipe_read);
  close(crash_ctx.pipe_write);

  if (collector_pid > 0) {
    reap_or_kill(collector_pid, REAP_COLLECTOR_TIMEOUT_MS, true);
  }
  if (receiver_pid > 0) {
    reap_or_kill(receiver_pid, REAP_RECEIVER_TIMEOUT_MS, true);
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
  // Make sure to not report externally sent signals.
  // These are always pure noise. (Note that si_pid is only set for some specific si_code values.)
#ifndef SI_TKILL
#define SI_TKILL SI_USER
#endif
  if (info &&
      ((info->si_code != SI_USER && info->si_code != SI_TKILL) || info->si_pid == getpid())) {
    // Defensive: ensure we report only once per process.
    // While a signal handler runs, by default, its signal is blocked, so the same signal
    // cannot re-enter in parallel. However, different signals may still
    // invoke our handler concurrently.
    // In our case, this potential race is benign.
    static bool already_collected = false;
    if (!already_collected) {
      already_collected = true;
      collect_crash(sig, context);
    }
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
