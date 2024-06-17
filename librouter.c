#define _GNU_SOURCE

#include <dlfcn.h>
#include <unistd.h>
#include <sys/syscall.h>
#include <stdio.h>
#include <string.h>

typedef int(*execve_t)(const char *, char *const [], char *const []);

static execve_t original_execve;
static int (*execve_datadog)(const char *, char *const [], char *const [], execve_t original_execve) = NULL;
static const char* (*get_libc_version)(void) = NULL;

// Creating a debug buffer at constructor time as the env variable
// DD_APM_INSTRUMENTATION_DEBUG is available only on execve call
#define MAX_DEBUG_LOG 1024
static char constructor_debug_buffer[MAX_DEBUG_LOG] = {0};
static size_t debug_index = 0;

static void add_constructor_debug_message(const char *message) {
    const size_t message_length = strlen(message);
    if (debug_index + message_length + 1 < MAX_DEBUG_LOG) {
        strncpy(&constructor_debug_buffer[debug_index], message, message_length);
        debug_index += message_length;
    }
}

static void print_on_debug(const char *caller_message, char *const envp[]) {
    const char *target = "DD_APM_INSTRUMENTATION_DEBUG=true";
    size_t target_len = strlen(target);
    if (envp == NULL) {
        return;
    }
    for (int i = 0; envp[i] != NULL; i++) {
        if (strncmp(envp[i], target, target_len) == 0) {
            if (debug_index > 0) {
                fprintf(stderr, "START_DEBUG_ROUTER%s\nEND_DEBUG_ROUTER\n", constructor_debug_buffer);
	    }
            fprintf(stderr, "%s\n", caller_message);
            return;
        }
    }
    return;
}

static void __attribute__((constructor)) init_execve_datadog(void) {
    void* default_scope = dlopen(NULL, RTLD_LAZY | RTLD_GLOBAL);
    if (!default_scope) {
        add_constructor_debug_message("\ndefault scope not found?");
        return;
    }
    const char *error = dlerror();
    // gnu_get_libc_version is available since glibc 2.1
    *(void **) (&get_libc_version) = dlsym(default_scope, "gnu_get_libc_version");
    const char* lib_path;
    error = dlerror();
    if (error == NULL && get_libc_version != NULL) {
        const char* version = get_libc_version();
        add_constructor_debug_message("\nglibc detected, version: ");
        add_constructor_debug_message(version);
        lib_path = LAUNCHER_PRELOAD_PATH;
    } else {
        if (error != NULL) {
            add_constructor_debug_message(error);
        }
        add_constructor_debug_message("\nmusl default, glibc not found");
        lib_path = MUSL_LAUNCHER_PRELOAD_PATH;
    }

    *(void **)(&original_execve) = dlsym(RTLD_NEXT, "execve");
    error = dlerror();
    if (error != NULL || original_execve == NULL || original_execve == execve) {
        if (original_execve == execve) {
            add_constructor_debug_message("\nthe execve adress we got from dlsym is the same as our override");
        }
        add_constructor_debug_message("\nfailed to get the original execve symbol: ");
        if (error != NULL) {
            add_constructor_debug_message(error);
        }
        original_execve = NULL;
    }

    // datadog_lib is loaded successfully if
    // - the library is found
    // - all the dependencies of the library are successfully loaded.
    // This means that the above if/else is an optimization and we could
    // just iterate over all libraries.
    // RTLD_NOW ensures that the library can be loaded and all of its symbols resolved
    // RTLD_LOCAL ensures that the library symbols are not exported to the global scope
    // RTLD_NODELETE ensures that the library is not unloaded on dlclose, making
    // execve_datadog always available
    void* datadog_lib = dlopen(lib_path, RTLD_NOW | RTLD_LOCAL | RTLD_NODELETE);
    error = dlerror();
    if (!datadog_lib || error != NULL) {
        add_constructor_debug_message("\nfailed opening datadog_lib: ");
        add_constructor_debug_message(lib_path);
        if (error != NULL) {
            add_constructor_debug_message(error);
        }
        dlclose(default_scope);
        return;
    }
    *(void **) (&execve_datadog) = dlsym(datadog_lib, "execve_datadog");
    error = dlerror();
    if (error != NULL || execve_datadog == NULL) {
        add_constructor_debug_message("\nfailed finding execve_datadog: ");
        if (error != NULL) {
            add_constructor_debug_message(error);
        }
        execve_datadog = NULL;
        dlclose(datadog_lib);
        dlclose(default_scope);
        return;
    }
    add_constructor_debug_message("\nloaded execve_datadog symbol from: ");
    add_constructor_debug_message(lib_path);
    dlclose(datadog_lib);
    dlclose(default_scope);
}

static int original_execve_shim(const char *path, char *const argv[], char *const envp[]) {
    if (original_execve == NULL) {
        // If we failed to grab the original execve, we ultimately invoke the syscall
        return (int)syscall(SYS_execve, path, argv, envp);
    }
    return original_execve(path, argv, envp);
}

__attribute__((visibility("default")))
int execve(const char *path, char *const argv[], char *const envp[]) {
    if (execve_datadog == NULL) {
        print_on_debug("falling back to original execve", envp);
        return original_execve_shim(path, argv, envp);
    }
    print_on_debug("calling datadog execve", envp);
    return execve_datadog(path, argv, envp, original_execve_shim);
}
