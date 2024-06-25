#include <dlfcn.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <stdarg.h>

static int debug_enabled = 0;

static const char* (*get_libc_version)(void) = NULL;
static void (*instrument_datadog)(void) = NULL;

static void set_debug_level() {
    char *debugEnv = getenv("DD_APM_INSTRUMENTATION_DEBUG");
    if (debugEnv != NULL && strcmp(debugEnv, "true") == 0) {
        debug_enabled = 1;
    }
}

__attribute__((format(printf, 1, 2)))
static void debug_printf(const char *format, ...) {
    if (debug_enabled && format != NULL) {
	va_list args;
        va_start(args, format);
        vfprintf(stderr, format, args);
	va_end(args);
    }
}

static void __attribute__((constructor)) init_datadog(void) {
    set_debug_level();
    void* default_scope = dlopen(NULL, RTLD_LAZY | RTLD_GLOBAL);
    if (!default_scope) {
        debug_printf("default scope not found?\n");
        return;
    }
    const char *error = dlerror();
    // gnu_get_libc_version is available since glibc 2.1
    *(void **) (&get_libc_version) = dlsym(default_scope, "gnu_get_libc_version");
    const char* lib_path;
    error = dlerror();
    if (error == NULL && get_libc_version != NULL) {
        const char* version = get_libc_version();
        debug_printf("glibc detected, version: %s\n", version);
        lib_path = LAUNCHER_PRELOAD_PATH;
    } else {
        if (error != NULL) {
            debug_printf("%s", error);
        }
        debug_printf("musl default, glibc not found\n");
        lib_path = MUSL_LAUNCHER_PRELOAD_PATH;
    }

    // datadog_lib is loaded successfully if
    // - the library is found
    // - all the dependencies of the library are successfully loaded.
    // This means that the above if/else is an optimization and we could
    // just iterate over all libraries.
    // RTLD_NOW ensures that the library can be loaded and all of its symbols resolved
    // RTLD_LOCAL ensures that the library symbols are not exported to the global scope
    void* datadog_lib = dlopen(lib_path, RTLD_NOW | RTLD_LOCAL);
    error = dlerror();
    if (!datadog_lib || error != NULL) {
        debug_printf("failed opening datadog_lib: %s\n", lib_path);
        if (error != NULL) {
            debug_printf("%s", error);
        }
        dlclose(default_scope);
        return;
    }
    *(void **) (&instrument_datadog) = dlsym(datadog_lib, "instrument_datadog");
    error = dlerror();
    if (error != NULL || instrument_datadog == NULL) {
        debug_printf("failed finding datadog_instrument\n");
        if (error != NULL) {
            debug_printf("%s", error);
        }
        dlclose(datadog_lib);
        dlclose(default_scope);
        return;
    }
    instrument_datadog();
    dlclose(datadog_lib);
    dlclose(default_scope);
}
