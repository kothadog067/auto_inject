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
#include <time.h>
#include <unistd.h>

#include <dd/configuration.h>
#include <dd/crashtracker.h>
#include <dd/go_processor.h>
#include <dd/inject.h>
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

static void log_injection_latency(struct timespec start, bool injection_result) {
  if (start.tv_nsec == 0 && start.tv_nsec == 0) {
    return;
  }

  struct timespec end = {0};
  if (clock_gettime(CLOCK_MONOTONIC, &end) < 0) {
    DD_LOG_ERROR("can't get clock end time");
    return;
  }

  double elapsed_ms =
      (double)(end.tv_sec - start.tv_sec) * 1000 + (double)(end.tv_nsec - start.tv_nsec) / 1e6;
  DD_LOG_INFO("injection duration: %.6f ms\n", elapsed_ms);
  TELEMETRY_TAG(injection_result_tag, "%b", injection_result);
  TELEMETRY_DISTRIBUTION("inject.latency.libinject", elapsed_ms, injection_result_tag);
}

static void __attribute__((constructor)) init_datadog(void) {
  struct timespec start_time = {0};
  if (clock_gettime(CLOCK_MONOTONIC, &start_time) < 0) {
    DD_LOG_ERROR("can't get clock start time");
  }

  DD_STAGE(START);

  // early bail if this is a re-exec
  // TODO: get rid of re-executing if possible
  // If we have to re-execute with execv, then we set this variable
  // to the pid of the current process. Check here to avoid recursion
  const char *force_exec_env = getenv(DD_FORCE_EXECV_ENVAR);
  if (force_exec_env) {
    DD_LOG_DEBUG("Re-exec detected!");
    errno = 0;
    // strtol will return -1, 0, realpid
    long pid = strtol(force_exec_env, NULL, 10);
    if (pid == getpid()) {
      unsetenv(DD_FORCE_EXECV_ENVAR);
      goto cleanup;
    }
  }

  // critical init - think well if you need to init in this step
  config_init();
  if (!config_is_enabled()) {
    DD_LOG_DEBUG("disabled flag set, not injecting");
    goto cleanup;
  }

  log_init();

  // safe to print logs
  DD_LOG_DEBUG("injector version: '%s'", INJECT_VERSION);
  DD_LOG_DEBUG("GO Process path: '%s'", go_processor_path());

  crashtracker_init();

  bool init_res = workload_selection_init();
  if (!init_res) {
    goto cleanup;
  }
  // from this point on it's safe to query workload selection (ie: wls_allow_injection())

  // normal init
  init_res = runtime_id_init();
  if (!init_res) {
    goto cleanup;
  }

  DD_STAGE(WLS_PLATFORM);
  init_res = platform_init(NULL);
  if (!init_res || !wls_allow_injection(false)) {
    goto cleanup;
  }

  init_res = process_init();
  if (!init_res || !wls_allow_injection(false)) {
    goto cleanup;
  }

  // Language detection
  language_init();

  // Record metadata
  record_memfd_info();

  DD_STAGE(WLS_LANGUAGE);
  if (!wls_allow_injection(true)) {
    goto cleanup;
  }

  const language_operations *language = language_detected();

  if (language) {
    // Inject the language SDK
    bool injection_result = language->inject();
    log_injection_latency(start_time, injection_result);
  } else {
    // We still need to call the Go process to process requirements.json
    go_processor_inject(NULL);
    DD_LOG_DEBUG("No known runtime was detected - not injecting!");
  }

cleanup:
  // Cleanup cannot be done in a lib destructor because it's not always called
  telemetry_release();
  crashtracker_uninstall();
  workload_selection_teardown();
  process_teardown();
  DD_LOG_DEBUG("injector finished");
  DD_STAGE(END);
}
