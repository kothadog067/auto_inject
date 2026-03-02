#define _GNU_SOURCE
#include <stdarg.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

#include <dd/arena.h>
#include <dd/arena_str.h>
#include <dd/envs_injector.h>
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
    DD_LOG_ERROR("failed to set injection enabled envars");
    goto handle_error;
  }

  const char *telemetry_forwarder = telemetry_forwarder_path();
  if (telemetry_forwarder == NULL ||
      !envs_add(envs, arena, "DD_TELEMETRY_FORWARDER_PATH", telemetry_forwarder)) {
    DD_LOG_ERROR("failed to set telemetry envars");
    goto handle_error;
  }

  return true;

handle_error:
  TELEMETRY_INCR("inject.anomaly", "reason:common_envs_error");
  return false;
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

  size_t cur_len = strlen(cur_value);
  size_t sep_len = strlen(separator);
  size_t inj_len = strlen(injected_value);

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
    cur_len = strlen(cur_value);
  } else if (max_len > 0 && cur_len + sep_len + inj_len > max_len) {
    return NULL;
  }

  if (prepend) {
    // LD_PRELOAD: keep launcher.preload.so first when prepending
    if (strcmp(name, "LD_PRELOAD") == 0) {
      char *launcher = strstr(cur_value, "/launcher.preload.so");
      if (launcher) {
        size_t total = cur_len + 1 + inj_len;
        if (max_len > 0 && total > max_len)
          return NULL;
        char *buf = arena_calloc(arena, char, total + 1);
        if (!buf)
          return NULL;

        char *end = launcher + strlen("/launcher.preload.so");
        size_t head = (size_t)(end - cur_value);
        memcpy(buf, cur_value, head);
        buf[head] = ' ';
        memcpy(buf + head + 1, injected_value, inj_len);
        memcpy(buf + head + 1 + inj_len, end, cur_len - head);
        return envs_add(envs, arena, name, buf);
      }
    }

    return envs_add(
        envs, arena, name, arena_str_concat(arena, injected_value, separator, cur_value, NULL)
    );
  }

  return envs_add(
      envs, arena, name, arena_str_concat(arena, cur_value, separator, injected_value, NULL)
  );
}
