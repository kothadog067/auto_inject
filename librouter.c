#define _GNU_SOURCE
#include <stdio.h>
#include <dlfcn.h>
#include <unistd.h>
#include <sys/syscall.h>

#define LIBC_BUFFER_SIZE 16
#define MUSL_PREFIX "musl"
#define GLIBC_PREFIX "glibc:"
#define GLIBC_PREFIX_SIZE sizeof(GLIBC_PREFIX)

static int debug_enabled = 0;

static void (*instrument_datadog)(const char *) = NULL;
static void (*trace_datadog)(void) = NULL;
static void (*datadog_fprint)(FILE *restrict stream, const char *restrict format, ...) = NULL;
static const char* (*get_libc_version)(void) = NULL;
static const char* (*datadog_getenv)(const char *name) = NULL;
static int (*datadog_strcmp)(const char *s1, const char *s2) = NULL;
static FILE *(*datadog_stderr) = NULL;
static void (*original_exit)(int status) = NULL;

static void setup_debugging() {
    *(void **) (&datadog_getenv) = dlsym(RTLD_DEFAULT, "getenv");
    if (datadog_getenv == NULL || dlerror() != NULL) {
	return;
    }
    *(void **) (&datadog_fprint) = dlsym(RTLD_DEFAULT, "fprintf");
    if (datadog_fprint == NULL || dlerror() != NULL) {
	return;
    }
    *(void **) (&datadog_strcmp) = dlsym(RTLD_DEFAULT, "strcmp");
    if (datadog_strcmp == NULL || dlerror() != NULL) {
	return;
    }
    datadog_stderr = dlsym(RTLD_DEFAULT, "stderr");
    if (datadog_stderr == NULL || dlerror() != NULL) {
	return;
    }
    const char* debug_env = datadog_getenv("DD_APM_INSTRUMENTATION_DEBUG");
    if (debug_env != NULL && datadog_strcmp(debug_env, "true") == 0) {
        debug_enabled = 1;
    }
}

static void debug_print(const char *message) {
    if (debug_enabled && message != NULL && datadog_fprint != NULL && datadog_stderr != NULL) {
        datadog_fprint(*datadog_stderr, message);
    }
}

static void __attribute__((constructor)) init_datadog(void) {
    setup_debugging();
    const char *error = dlerror();
    // gnu_get_libc_version is available since glibc 2.1
    *(void **) (&get_libc_version) = dlsym(RTLD_DEFAULT, "gnu_get_libc_version");
    const char* lib_path;
    char libc_buffer[LIBC_BUFFER_SIZE] = GLIBC_PREFIX;
    const char *libc = libc_buffer;
    error = dlerror();
    if (error == NULL && libc_buffer != NULL) {
        const char *version = get_libc_version();
        if (version) {
            int offset = GLIBC_PREFIX_SIZE - 1;
            for (; *version && offset < (LIBC_BUFFER_SIZE - 1); ++offset, ++version) {
                libc_buffer[offset] = *version;
            }
            libc_buffer[offset] = '\0';
        }
        debug_print("\nglibc detected, version: ");
        debug_print(libc);
        debug_print("\n");
        lib_path = LAUNCHER_PRELOAD_PATH;
    } else {
        libc = MUSL_PREFIX;
        debug_print("\nmusl default, glibc not found: ");
        debug_print(error);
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
        debug_print("\nfailed opening datadog_lib: ");
        debug_print(lib_path);
        debug_print("\n error: ");
        debug_print(error);
        return;
    }
    *(void **) (&instrument_datadog) = dlsym(datadog_lib, "instrument_datadog");
    error = dlerror();
    if (error != NULL || instrument_datadog == NULL) {
        debug_print("\nfailed loading symbol instrument_datadog, error: ");
        debug_print(error);
        dlclose(datadog_lib);
        return;
    }
    instrument_datadog(libc);
    dlclose(datadog_lib);


    *(void **)(&original_exit) = dlsym(RTLD_NEXT, "_exit");
    error = dlerror();
    if (error != NULL || original_exit == NULL || original_exit == _exit) {
      if (original_exit == _exit) {
        debug_print("\nthe _exit adress we got from dlsym is the same as our override");
      }
      debug_print("\nfailed to get the original _exit symbol: ");
      if (error != NULL) {
        debug_print(error);
      }
      original_exit = NULL;
    }
}

static void __attribute__((destructor)) close_datadog(void) {
    setup_debugging();
    if (datadog_getenv == NULL) {
	return;
    }
    const char* trace_process = datadog_getenv("DD_TRACE_PROCESS");
    if (trace_process != NULL && datadog_strcmp(trace_process, "true") != 0) {
	return;
    }
    const char *error = dlerror();
    // gnu_get_libc_version is available since glibc 2.1
    *(void **) (&get_libc_version) = dlsym(RTLD_DEFAULT, "gnu_get_libc_version");
    const char* lib_path;
    char libc_buffer[LIBC_BUFFER_SIZE] = GLIBC_PREFIX;
    const char *libc = libc_buffer;
    error = dlerror();
    if (error == NULL && libc_buffer != NULL) {
        const char *version = get_libc_version();
        if (version) {
            int offset = GLIBC_PREFIX_SIZE - 1;
            for (; *version && offset < (LIBC_BUFFER_SIZE - 1); ++offset, ++version) {
                libc_buffer[offset] = *version;
            }
            libc_buffer[offset] = '\0';
        }
        debug_print("\nglibc detected, version: ");
        debug_print(libc);
        debug_print("\n");
        lib_path = LAUNCHER_PRELOAD_PATH;
    } else {
        libc = MUSL_PREFIX;
        debug_print("\nmusl default, glibc not found: ");
        debug_print(error);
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
        debug_print("\nfailed opening datadog_lib: ");
        debug_print(lib_path);
        debug_print("\n error: ");
        debug_print(error);
        return;
    }
    *(void **) (&trace_datadog) = dlsym(datadog_lib, "trace_datadog");
    error = dlerror();
    if (error != NULL || trace_datadog == NULL) {
        debug_print("\nfailed loading symbol instrument_datadog, error: ");
        debug_print(error);
        dlclose(datadog_lib);
        return;
    }
    trace_datadog();
    dlclose(datadog_lib);
}

static void original_exit_shim(int status) {
    if (original_exit == NULL) {
        // If we failed to grab the original _exit, we ultimately invoke the syscall
        syscall(SYS_exit_group, status);
    }
    original_exit(status);
}

__attribute__((visibility("default")))
void _exit(int status) {
    close_datadog();
    original_exit_shim(status);
    // copied from https://git.musl-libc.org/cgit/musl/tree/src/exit/_Exit.c to avoid a warning because the function is marked as noreturn
    for (;;) {
        syscall(SYS_exit, status);
    }
}
