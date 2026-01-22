#include <dd/envs_injector.h>
#include <dd/inject.h>
#include <dd/log.h>
#include <dd/telemetry.h>

#include <windows.h>

#include <Errhandlingapi.h>
#include <processenv.h>

#define COMMON_ENVS_ARENA_SIZE 2048

bool envs_injector_inject(env_t *envs) {
  uint8_t arena_buffer[COMMON_ENVS_ARENA_SIZE] = {0};
  arena_t arena = arena_new(arena_buffer, sizeof(arena_buffer));

  if (!add_common_envs(&envs, &arena)) {
    return false;
  }

  for (const env_t *env = envs; env != NULL; env = env->next) {
    if (SetEnvironmentVariableA(env->name, env->value) == 0) {
      DD_LOG_ERROR(
          "failed to set environment variable \"%s\" (error code = %ld)", env->name, GetLastError()
      );
      TELEMETRY_INCR("inject.anomaly", "reason:setenv_error");
    }
  }
  return true;
}
