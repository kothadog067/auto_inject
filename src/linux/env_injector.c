#define _GNU_SOURCE

#include <dd/arena.h>
#include <dd/configuration.h>
#include <dd/envs_injector.h>
#include <dd/go_processor.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/process.h>
#include <dd/runtime_id.h>
#include <dd/telemetry.h>

#include <errno.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

#define COMMON_ENVS_ARENA_SIZE 2048

void envs_injector_inject(env_t *envs) {
  if (!config_telemetry_is_enabled()) {
    DD_LOG_INFO("telemetry is disabled by environment variable DD_INSTRUMENTATION_TELEMETRY_ENABLED"
    );
  }

  if (!envs) {
    return;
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

    injection_metadata_t meta = {
        .component = "injector",
        .component_version = INJECT_VERSION,
        .result = INJECTION_RESULT_SUCCESS,
        .result_reason = "the tracer was successfully injected",
        .result_class = INJECTION_RESULT_CLASS_SUCCESS,
        .runtime_id = get_runtime_id(),
        .command_line = process_get_command_line(),
        .timestamp_millis = (int64_t)time(NULL) * 1000,
        .create_time_millis = 0,  // unknown; process start time would need /proc/self/stat
        .language = language_name(),
    };

    if (need_execv) {
      telemetry_send_injection_metadata(&meta);
      TELEMETRY_INCR("inject.success", config_is_inject_forced() ? "injection_forced:true" : NULL);
      if (!execv_self()) {
        DD_LOG_ERROR("error while re-executing with execv");
      }
    }

    telemetry_send_injection_metadata(&meta);
    TELEMETRY_INCR("inject.success", config_is_inject_forced() ? "injection_forced:true" : NULL);
    return;
  }
}
