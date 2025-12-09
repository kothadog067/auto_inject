#define _GNU_SOURCE
#include <stdarg.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

#include <dd/arena.h>
#include <dd/arena_str.h>
#include <dd/envs_injector.h>
#include <dd/go_processor.h>
#include <dd/inject.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/paths.h>
#include <dd/process.h>
#include <dd/strings.h>
#include <dd/telemetry.h>
#include <dd/version.h>

bool add_common_envs(env_t **envs, arena_t *arena) {
  const char *platform_tag =
      arena_str_concat(arena, "_dd.injection.mode:", config_injection_platform_str(), NULL);
  if (!platform_tag || !envs_add(envs, arena, "DD_INJECTION_ENABLED", "tracer") ||
      !envs_merge(envs, arena, "DD_TAGS", platform_tag, ",", ENV_PREPEND, 0)) {
  handle_error:
    DD_LOG_ERROR("failed to set common env vars");
    TELEMETRY_INCR("inject.anomaly", "reason:common_envs_error");
    return false;
  }

  const char *telemetry_forwarder = telemetry_forwarder_path();
  if (telemetry_forwarder == NULL ||
      !envs_add(envs, arena, "DD_TELEMETRY_FORWARDER_PATH", telemetry_forwarder)) {
    goto handle_error;
  }

  // Inject the envs var computed in the C code
  if (config_new_injection_mode()) {
    DD_LOG_DEBUG("setting envs using new injection mode");
    bool need_execv = false;
    for (env_t *env = envs; env; env = env->next) {
      if (strcmp(env->name, "LD_PRELOAD") == 0) {
        need_execv = true;
      }
      setenv(env->name, env->value, 1);
    }

    if (need_execv) {
      if (!execv_self()) {
        DD_LOG_ERROR("error while re-executing with execv");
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

void envs_injector_inject_using_go() {
  go_processor_inject(NULL);
}

env_t *envs_add(env_t **envs, arena_t *arena, const char *name, const char *value) {
  if (!arena || !name || !value) {
    return NULL;
  }

  env_t *new_env = arena_calloc(arena, env_t, 1);
  if (!new_env) {
    return NULL;
  }

  new_env->name = name;
  new_env->value = value;
  new_env->next = *envs;

  *envs = new_env;

  return new_env;
}

env_t *envs_get(env_t *envs, const char *name) {
  while (envs) {
    if (str_equal(envs->name, name)) {
      return envs;
    }
    envs = envs->next;
  }

  return NULL;
}

size_t envs_count(env_t *envs) {
  size_t count = 0;
  while (envs) {
    count++;
    envs = envs->next;
  }
  return count;
}

env_t *envs_merge(
    env_t **envs,
    arena_t *arena,
    const char *name,
    const char *injected_value,
    const char *separator,
    bool prepend,
    size_t max_len
) {
  if (!arena || !name || !injected_value) {
    return NULL;
  }

  char *cur_value = getenv(name);

  // No value already set
  if (!cur_value) {
    return envs_add(envs, arena, name, injected_value);
  }

  char *found_pos = strstr(cur_value, injected_value);

  // Our value is already present in the current value
  if (found_pos != NULL) {
    // Found, and at the right position
    if (prepend && found_pos == cur_value) {
      return envs_add(envs, arena, name, arena_str_dup(arena, cur_value));
    }

    // Remove the value to merge from the current value
    cur_value = arena_str_dup(arena, cur_value);
    if (!cur_value) {
      return NULL;
    }
    str_remove(cur_value, arena_str_concat(arena, separator, injected_value, NULL));
  } else if (max_len > 0 &&
             strlen(cur_value) + strlen(separator) + strlen(injected_value) > max_len) {
    return NULL;
  }

  if (prepend) {
    return envs_add(
        envs, arena, name, arena_str_concat(arena, injected_value, separator, cur_value, NULL)
    );
  }

  return envs_add(
      envs, arena, name, arena_str_concat(arena, cur_value, separator, injected_value, NULL)
  );
}
