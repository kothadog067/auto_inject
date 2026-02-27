#define _GNU_SOURCE

#include "nginx.h"
#include "nginx_args.h"
#include "version.h"

#include <dd/injection_metadata_tracker.h>
#include <dd/log.h>
#include <dd/process.h>
#include <dd/telemetry.h>
#include <errno.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

EXTERN_WEAK void ngx_master_process_cycle(void);

static version_tuple_t version = {.init = false};

const version_tuple_t *nginx_get_version(void) {
  if (!version.init) {
    nginx_version_extraction(&version);
  }
  return (const version_tuple_t *)&version;
}

bool nginx_match(void) {
  return ngx_master_process_cycle != NULL;
}

bool execv_with_module(const char *nginx_module) {
  char pid[8] = {0};
  snprintf(pid, sizeof(pid), "%d", getpid());

  DD_LOG_DEBUG("re-exec required");

  const args_t *orig_args = process_get_args();
  if (!orig_args) {
    DD_LOG_ERROR("cannot re-exec, failed to identify process args");
    TELEMETRY_INCR("inject.error", "reason:failed_to_find_argv");
    return false;
  }

  args_t *new_args = nginx_build_args_with_module(orig_args, nginx_module);
  if (!new_args) {
    DD_LOG_ERROR("failed to build args with module");
    return false;
  }

  if (setenv(DD_FORCE_EXECV_ENVAR, pid, 1) != 0) {
    DD_LOG_ERROR(
        "cannot re-exec, failed to set %s: %s (errno=%d)", DD_FORCE_EXECV_ENVAR, strerror(errno),
        errno
    );
    TELEMETRY_INCR("inject.error", "reason:setenv_failed");
    nginx_free_args(new_args);
    return false;
  }

  // Run the rexec
  execv(process_main_exec_path(), new_args->argv);

  // If execv returns, there was an error
  int saved_errno = errno;
  DD_LOG_ERROR(
      "cannot re-exec, returned from execv: %s (errno=%d)", strerror(saved_errno), saved_errno
  );
  TELEMETRY_INCR("inject.error", "reason:execv_self_execv");
  nginx_free_args(new_args);

  return false;
}

void nginx_inject(void) {
  char package_path[PATH_MAX] = {0};
  if (!language_package_path(
          package_path, "datadog-nginx-ssi", "version", (const char *[]){"nginx", NULL}
      )) {
    DD_LOG_ERROR("nginx-datadog package not found");
    set_injection_metadata_abort_not_installed();
    return;
  }

  // Get nginx version for module path lookup
  const version_tuple_t *ver = nginx_get_version();
  if (!ver->init || ver->string[0] == '\0') {
    DD_LOG_ERROR("nginx version not detected, cannot find module");
    return;
  }

  // Module path: {package_path}/nginx/{major}.{minor}.{patch}/ngx_http_datadog_module.so
  size_t len = strlen(package_path);
  snprintf(
      package_path + len, PATH_MAX - len, "/nginx/%zu.%zu.%zu/ngx_http_datadog_module.so",
      ver->semver.major, ver->semver.minor, ver->semver.patch
  );

  if (access(package_path, R_OK) == -1) {
    DD_LOG_ERROR("module not found in %s", package_path);
    return;
  }

  execv_with_module(package_path);
}

const language_operations nginx_operations = {
    .codename = "nginx",
    .get_version = nginx_get_version,
    .is_match = nginx_match,
    .inject = nginx_inject,
};
