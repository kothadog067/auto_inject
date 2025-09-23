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
#include <dd/strings.h>
#include <dd/telemetry.h>
#include <dd/version.h>

#define INJECTION_MODE_TAG "_dd.injection.mode:"
#define ENV_DD_TAGS "DD_TAGS"

#define COMMON_ENVS_ARENA_SIZE 2048

static const char *merge_tags(arena_t *arena) {
  const char *tags = getenv(ENV_DD_TAGS);
  const char *platform = config_injection_platform_str();

  if (!tags) {
    return arena_str_concat(arena, INJECTION_MODE_TAG, platform, NULL);
  }

  // If the injection mode tag is already present, return the original tags
  if (strstr(tags, INJECTION_MODE_TAG) != NULL) {
    return tags;
  }

  return arena_str_concat(arena, tags, ",", INJECTION_MODE_TAG, platform, NULL);
}

const char *
envs_merge_env(arena_t *arena, const char *env_name, const char *env_value, const char *sep) {
  char *prev_value = getenv(env_name);

  if (!prev_value || prev_value[0] == '\0') {
    return arena_str_dup(arena, env_value);
  }

  // Check if the value to merge is already in the previous value
  if (strstr(prev_value, env_value) != NULL) {
    return arena_str_dup(arena, prev_value);
  }

  return arena_str_concat(arena, prev_value, sep, env_value, NULL);
}

void envs_injector_inject(env_t *envs) {
  uint8_t arena_buffer[COMMON_ENVS_ARENA_SIZE] = {0};
  arena_t arena = arena_new(arena_buffer, sizeof(arena_buffer));

  if (!envs) {
    goto out;
  }

  // Add the common injection env vars
  if (!envs_add(&envs, &arena, "DD_INJECTION_ENABLED", "tracer") ||
      !envs_add(&envs, &arena, "DD_TELEMETRY_FORWARDER_PATH", PROCESS_PATH) ||
      !envs_add(&envs, &arena, "DD_TAGS", merge_tags(&arena))) {
    DD_LOG_ERROR("failed to set common env vars");
    TELEMETRY_INCR("inject.anomaly", "reason:common_envs_error");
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
    for (env_t *env = envs; env; env = env->next) {
      setenv(env->name, env->value, 1);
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
