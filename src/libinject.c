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
 */

#define _GNU_SOURCE
#include <fcntl.h>
#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/types.h>
#include <unistd.h>

#include <dd/configuration.h>
#include <dd/crashtracker.h>
#include <dd/go_processor.h>
#include <dd/inject.h>
#include <dd/injection_metadata_tracker.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/memfd.h>
#include <dd/platform.h>
#include <dd/policies.h>
#include <dd/process.h>
#include <dd/runtime_id.h>
#include <dd/sigsetjmp.h>
#include <dd/telemetry.h>
#include <dd/workload_selection.h>

static bool injection_enabled() {
  DD_STAGE(INJECTION_ENABLED);

  if (!config_is_enabled()) {
    DD_LOG_DEBUG("disabled flag set, not injecting");
    set_injection_metadata_abort_due_to_disabled();
    return false;
  }

  // If we have to re-execute with execv, then we set this variable
  // to the pid of the current process. Check here to avoid recursion
  const char *force_exec_env = getenv(DD_FORCE_EXECV_ENVAR);
  if (force_exec_env) {
    char pid[8] = {0};
    snprintf(pid, sizeof(pid), "%d", getpid());
    if (strcmp(force_exec_env, pid) == 0) {
      DD_LOG_DEBUG("re-execution of library, not re-injecting");
      unsetenv(DD_FORCE_EXECV_ENVAR);
      set_injection_metadata_success_reexec();
      return false;
    }
  }

  return true;
}

static bool injection_safe() {
  DD_STAGE(INJECTION_SAFE);

  if (strstr(process_main_exec_path(), "/ksh9")) {
    DD_LOG_WARNING("unsafe executable 'ksh' detected, aborting");
    set_injection_metadata_abort_due_to_unsafe_exe();
    return false;
  }

  return true;
}

static void __attribute__((constructor)) init_datadog(void) {
  DD_STAGE(START);
  // critical init - think well if you need to init in this step
  config_init();
  log_init();
  crashtracker_init();

  injection_metadata_tracker_init(INJECT_VERSION);

  workload_selection_init();
  // from this point on it's safe to query workload selection (ie: wls_allow_injection())

  // normal init
  runtime_id_init();

  platform_init(NULL);
  DD_STAGE(WLS_PLATFORM);
  if (!wls_allow_injection(false)) {
    set_injection_metadata_abort_due_to_wls();
    goto cleanup;
  }

  process_init();
  set_injection_metadata_command_line(process_main_exec_path());

  DD_STAGE(WLS_PROCESS);
  if (!wls_allow_injection(false)) {
    set_injection_metadata_abort_due_to_wls();
    goto cleanup;
  }

  DD_STAGE(INJECTOR_PRINT_DEBUG);
  DD_LOG_DEBUG("injector version: '%s'", INJECT_VERSION);
  DD_LOG_DEBUG("GO Process path: '%s'", go_processor_path());
  DD_LOG_DEBUG("Main executable path: '%s'", process_main_exec_path());
  DD_LOG_DEBUG("runtime ID: '%s'", get_runtime_id());
  DD_LOG_DEBUG("hostname: '%s'", platform_hostname());
  DD_LOG_DEBUG("debug flag set, running injection");

  if (!injection_enabled() || !injection_safe()) {
    goto cleanup;
  }

  // Language detection
  language_init();
  set_injection_metadata_language(language_name());

  DD_LOG_DEBUG("detected language: '%s'", language_name());
  DD_LOG_DEBUG("detected language version: '%s'", language_version());

  // Record metadata
  record_memfd_info();

  DD_STAGE(WLS_LANGUAGE);
  if (!wls_allow_injection(true)) {
    set_injection_metadata_abort_due_to_wls();
    goto cleanup;
  }

  const language_operations *language = language_detected();
  if (language) {
    // Inject the language SDK
    set_injection_metadata_success();
    language->inject();
  } else {
    // We still need to call the Go process to potentially ban shell scripts
    set_injection_metadata_abort_due_to_language_unknown();
    go_processor_inject(NULL);
  }

cleanup:
  // Cleanup cannot be done in a lib destructor because it's not always called
  send_injection_metadata();
  telemetry_release();
  crashtracker_uninstall();
  workload_selection_teardown();
  process_teardown();
  DD_LOG_DEBUG("injector finished");
  DD_STAGE(END);
}
