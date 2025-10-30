#define _GNU_SOURCE

#include "nginx.h"

#include <dd/log.h>
#include <dd/process.h>
#include <dd/telemetry.h>
#include <unistd.h>

EXTERN_WEAK void ngx_master_process_cycle(void);

int nginx_get_version_string(char *, size_t) {
  // TODO: read binary and search for `nginx/X.Y.Z`
  return 0;
  /*const char *path = process_main_exec_path();
  FILE *file = fopen(path, "rb");
  if (file == NULL) {
    return 1;
  }

  fclose(file);
  return 0;*/
}

int nginx_match(void) {
  return ngx_master_process_cycle != NULL ? 1 : 0;
}

bool execv_with_module(const char *nginx_module) {
  char pid[8] = {0};
  snprintf(pid, sizeof(pid), "%d", getpid());

  DD_LOG_DEBUG("re-exec required");

  args_t *args = process_get_args();
  if (!args) {
    DD_LOG_ERROR("cannot re-exec, failed to identify process args");
    TELEMETRY_INCR("inject.error", "reason:failed_to_find_argv");
    return false;
  }

  char buffer[PATH_MAX];
  snprintf(buffer, sizeof(buffer), "load_module %s;", nginx_module);

  char **new_args = calloc((size_t)args->argc + 2, sizeof(char *));
  // Copy original argv contents to new argv
  for (int i = 0; i < args->argc; ++i) {
    new_args[i] = args->argv[i];
  }
  new_args[args->argc] = (char *)"-g";
  new_args[args->argc + 1] = buffer;
  new_args[args->argc + 2] = NULL;

  setenv(DD_FORCE_EXECV_ENVAR, pid, 1);

  // Run the rexec
  execv(process_main_exec_path(), new_args);

  // If execv returns, there was an error
  DD_LOG_ERROR("cannot re-exec, returned from execv");
  TELEMETRY_INCR("inject.error", "reason:execv_self_execv");
  return false;
}

void nginx_inject(void) {
  char package_path[PATH_MAX] = {0};
  if (!language_package_path(package_path, "", "", (const char *[]){"nginx"})) {
    DD_LOG_ERROR("nginx-datadog package not found");
    return;
  }

  // TODO: Reuse the buffer.
  const char module_name[] = "ngx_http_datadog_module.so";
  char module_path[sizeof(package_path) + sizeof(module_name)] = {0};
  snprintf(
      module_path, sizeof(module_path) + sizeof(module_name), "%s/%s", package_path, module_name
  );
  if (access(module_path, F_OK) == -1) {
    DD_LOG_ERROR("module not found in %s", module_path);
    return;
  }

  execv_with_module(module_path);
}

const language_operations nginx_operations = {
    .codename = "nginx",
    .get_version_string = nginx_get_version_string,
    .is_match = nginx_match,
    .inject = nginx_inject,
};
