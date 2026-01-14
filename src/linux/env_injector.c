#define _GNU_SOURCE

#include <dd/arena.h>
#include <dd/envs_injector.h>
#include <dd/go_processor.h>
#include <dd/log.h>
#include <dd/process.h>
#include <dd/telemetry.h>

#include <errno.h>
#include <stdlib.h>
#include <string.h>

#define COMMON_ENVS_ARENA_SIZE 2048

void envs_injector_inject(env_t *envs) {
  if (!envs) {
    goto out;
  }

  uint8_t arena_buffer[COMMON_ENVS_ARENA_SIZE] = {0};
  arena_t arena = arena_new(arena_buffer, sizeof(arena_buffer));

  if (!add_common_envs(&envs, &arena)) {
    envs = NULL;
  }

  // Debug: print the envs
  if (config_log_level() >= LOG_DEBUG) {
    env_t *cur = envs;
    while (cur) {
      DD_LOG_DEBUG("injection config: %s=%s", cur->name, cur->value);
      cur = cur->next;
    }
  }

  // Inject the envs var computed in the C code
  if (config_new_injection_mode()) {
    DD_LOG_DEBUG("setting envs using new injection mode");
    bool need_execv = false;
    for (env_t *env = envs; env; env = env->next) {
      if (strcmp(env->name, "LD_PRELOAD") == 0) {
        need_execv = true;
      }
      if (setenv(env->name, env->value, 1) != 0) {
        DD_LOG_ERROR(
            "failed to set environment variable \"%s\" (error code = %d)", env->name, errno
        );
        TELEMETRY_INCR("inject.anomaly", "reason:setenv_error");
      }
    }

    if (need_execv) {
      if (is_environ_original_envp()) {
        if (!execv_self()) {
          DD_LOG_ERROR("error while re-executing with execv");
        }
      }
    }

    TELEMETRY_INCR("inject.success");
    return;
  }

out:
  // Inject the env vars computed by the Go process.
  // We pass the envs computed above to compare with the ones from the Go process.
  go_processor_inject(envs);
}
