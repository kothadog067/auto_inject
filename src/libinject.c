/**
 * This code will potentially be loaded and run in all processes a
 * hundred thousand hosts.
 *
 * We need to be extra carreful to not introduce or vulnerabilities
 * or bugs. To ensure safety, we need to enforce a few rules:
 *
 * ## 1. Sybmol visibility:
 *
 * Since we are using LD_PRELOAD, we need to make sure the flag `-fvisibility=hidden` is set in the
 * Makefile - this will ensure no exported symbols will 'hijack' other symbols. In case we do want
 * to hijack\hook a symbol we can explicitly change the symbol's visibility to `default` by adding
 * the following `__attribute__((visibility("default")))`
 *
 * ## 2. Memory Safety:
 *
 * C arrays are dangerous because of out-of-bound access.
 *
 * - We should restrict the use of null-terminated char* as much as possible.
 *
 * - All arrays passed as parameters or returned should have an extra size_t
 *   length parameter attached.
 *
 * - All indexing should either:
 *   (1) have a check for the array length associated,
 *                        - or -
 *   (2) have a comment explaining why this is valid.
 *
 * ## 3. Error Handling:
 *
 * Obviously, not handling errors correctly causees logic bugs and unexpected
 * behaviours.
 *
 * - All functions producing errors that need to be handled return a `result`
 *   type.
 *
 * - Every time a function returns a `result`, we must check if it is an error
 *   with `is_error(res)`.
 */

#define _GNU_SOURCE
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <limits.h>
#include <signal.h>
#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/time.h>
#include <sys/types.h>
#include <sys/wait.h>
#include <unistd.h>

#include <dd/arena.h>
#include <dd/configuration.h>
#include <dd/glibc_compat.h>
#include <dd/go_processor.h>
#include <dd/inject.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/memfd.h>
#include <dd/platform.h>
#include <dd/proc_pid_maps.h>
#include <dd/process.h>
#include <dd/runtime_id.h>
#include <dd/sigsetjmp.h>
#include <dd/telemetry.h>
#include <dd/workload_selection.h>

static bool injection_enabled() {
  if (!config_is_enabled()) {
    DD_LOG_DEBUG("disabled flag set, not injecting");
    return false;
  }

  // If we have to re-execute with execv, then we set this variable
  // to the pid of the current process. Check here to avoid recursion
  const char *force_exec_env = getenv(DD_FORCE_EXECV_ENVAR);
  if (force_exec_env) {
    char pid[8];
    sprintf(pid, "%d", getpid());
    if (strcmp(force_exec_env, pid) == 0) {
      DD_LOG_DEBUG("re-execution of library, not re-injecting");
      unsetenv(DD_FORCE_EXECV_ENVAR);
      return false;
    }
  }

  return true;
}

static bool injection_safe() {
  if (strstr(process_main_exec_path(), "/ksh9")) {
    DD_LOG_WARNING("unsafe executable 'ksh' detected, aborting");
    return false;
  }

  return true;
}

static void __attribute__((constructor)) init_datadog(void) {
  runtime_id_init();
  config_init();
  log_init();

  DD_LOG_DEBUG("injector version: '%s'", INJECT_VERSION);
  DD_LOG_DEBUG("GO Process path: '%s'", PROCESS_PATH);
  DD_LOG_DEBUG("Main executable path: '%s'", process_main_exec_path());
  DD_LOG_DEBUG("debug flag set, running injection");

  // Workload selection
  wls_init();
  if (allow_injection() == EVAL_RESULT_FALSE) {
    DD_LOG_DEBUG("Workload selection denied injection -- exiting");
    return;
  } else {
    DD_LOG_DEBUG("Workload selection allowed injection -- continuing");
  }

  process_init();
  platform_init(0);

  if (!injection_enabled() || !injection_safe()) {
    return;
  }

  // Language detection
  language_init();
  DD_LOG_DEBUG("detected language: '%s'", language_name());
  DD_LOG_DEBUG("detected language version: '%s'", language_version());

  // Record metadata
  record_memfd_info();

  const language_operations *language = language_detected();
  if (language) {
    // Inject the language SDK
    language->inject();
  } else {
    // We still need to call the Go process to potentially ban shell scripts
    go_processor_inject(NULL);
  }

  // Cleanup cannot be done in a lib destructor because it's not always called
  telemetry_client_release();
}
