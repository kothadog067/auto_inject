#define _GNU_SOURCE

#include "nginx.h"
#include "nginx_args.h"
#include "version.h"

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
  if (!ngx_master_process_cycle) {
    return false;
  }

  nginx_version_extraction(&version);
  DD_LOG_DEBUG("finished nginx version extraction");
  return true;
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

  int new_argc = 0;
  char **new_args = nginx_build_args_with_module(args, nginx_module, &new_argc);
  if (!new_args) {
    DD_LOG_ERROR("failed to build args with module");
    return false;
  }

  setenv(DD_FORCE_EXECV_ENVAR, pid, 1);

  // Run the rexec
  execv(process_main_exec_path(), new_args);

  // If execv returns, there was an error
  DD_LOG_ERROR("cannot re-exec, returned from execv: %s", strerror(errno));
  TELEMETRY_INCR("inject.error", "reason:execv_self_execv");

  // Clean up (though we shouldn't reach here if execv succeeds)
  for (int i = 0; i < new_argc; ++i) {
    if (new_args[i]) {
      // Only free if it's not from original args and contains our directive
      bool is_original = false;
      for (int j = 0; j < args->argc; ++j) {
        if (new_args[i] == args->argv[j]) {
          is_original = true;
          break;
        }
      }
      if (!is_original) {
        free(new_args[i]);
      }
    }
  }
  free(new_args);

  return false;
}

void nginx_inject(void) {
  char package_path[PATH_MAX] = {0};
  // TODO: @pawelchcki update once packaged nginx is up
  if (!language_package_path(
          package_path, "placeholder-package-nginx", "", (const char *[]){"nginx", NULL}
      )) {
    DD_LOG_ERROR("nginx-datadog package not found");
    return;
  }

  // TODO @pawel - use proper nginx paths once packaging is done
  const char *module_name = "ngx_http_datadog_module.so";
  size_t len = strlen(package_path);
  snprintf(package_path + len, PATH_MAX - len, "/%s", module_name);
  if (access(package_path, F_OK) == -1) {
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
