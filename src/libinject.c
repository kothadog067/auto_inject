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
#include <dlfcn.h>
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
      return false;
    }
  }

  return true;
}

static bool injection_safe() {
  DD_STAGE(INJECTION_SAFE);

  if (strstr(process_main_exec_path(), "/ksh9")) {
    DD_LOG_WARNING("unsafe executable 'ksh' detected, aborting");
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

  workload_selection_init();
  // from this point on it's safe to query workload selection (ie: wls_allow_injection())

  // normal init
  runtime_id_init();

  platform_init(NULL);
  DD_STAGE(WLS_PLATFORM);
  if (!wls_allow_injection(false)) {
    goto cleanup;
  }

  process_init();
  DD_STAGE(WLS_PROCESS);
  if (!wls_allow_injection(false)) {
    goto cleanup;
  }

  DD_STAGE(INJECTOR_PRINT_DEBUG);
  DD_LOG_DEBUG("injector version: '%s'", INJECT_VERSION);
  DD_LOG_DEBUG("GO Process path: '%s'", PROCESS_PATH);
  DD_LOG_DEBUG("Main executable path: '%s'", process_main_exec_path());
  DD_LOG_DEBUG("runtime ID: '%s'", get_runtime_id());
  DD_LOG_DEBUG("debug flag set, running injection");

  if (!injection_enabled() || !injection_safe()) {
    goto cleanup;
  }

  // Language detection
  language_init();
  DD_LOG_DEBUG("detected language: '%s'", language_name());
  DD_LOG_DEBUG("detected language version: '%s'", language_version());

  // Record metadata
  record_memfd_info();

  DD_STAGE(WLS_LANGUAGE);
  if (!wls_allow_injection(true)) {
    goto cleanup;
  }

  const language_operations *language = language_detected();
  if (language) {
    // Inject the language SDK
    language->inject();
  } else {
    // We still need to call the Go process to potentially ban shell scripts
    go_processor_inject(NULL);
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

// Define the function pointer type for the real __libc_start_main
typedef int (*libc_start_main_t)(
    int (*main)(int, char **, char **),
    int argc,
    char **argv,
    int (*init)(int, char **, char **),
    void (*fini)(void),
    void (*rtld_fini)(void),
    void *stack_end
);

// Our custom override for __libc_start_main
__attribute__((visibility("default")))
int __libc_start_main(
    int (*main)(int, char **, char **),
    int argc,
    char **argv,
    int (*init)(int, char **, char **),
    void (*fini)(void),
    void (*rtld_fini)(void),
    void *stack_end
) {
    // Get a handle to the real __libc_start_main
    // Use a union to avoid ISO C pedantic warning about casting void* to function pointer
    union {
        void *ptr;
        libc_start_main_t func;
    } real_main;
    real_main.ptr = dlsym(RTLD_NEXT, "__libc_start_main");
    libc_start_main_t real_libc_start_main = real_main.func;

    // It's good practice to check if dlsym succeeded
    if (!real_libc_start_main) {
        // This is a catastrophic failure, the application will likely not start.
        // Using a raw fprintf because our logger might not be initialized.
        fprintf(stderr, "Error: could not find real __libc_start_main\n");
        return 1;
    }

    // --- CUSTOM LOGIC GOES HERE ---
    // At this point, you can run your custom code.
    // For example, you can log that the function has been intercepted.
    // Note that the logging system inside libinject.c might not be fully
    // initialized here, depending on the execution order of constructors.
    // For initial testing, a simple printf might be more reliable.
    printf("Datadog-Inject: Intercepted __libc_start_main!\n");


    // Call the real __libc_start_main to continue normal application execution
    return real_libc_start_main(main, argc, argv, init, fini, rtld_fini, stack_end);
}
