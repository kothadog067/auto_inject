#define _GNU_SOURCE
#include "jvm.h"

#include <dd/arena_str.h>
#include <dd/log.h>
#include <dd/telemetry.h>

#define ENV_JAVA_TOOL_OPTIONS "JAVA_TOOL_OPTIONS"
#define DATADOG_JAVA_AGENT "dd-java-agent.jar"
#define ENVS_ARENA_SIZE 65536  // 64KiB

// This should be available in all OpenJDK/OracleJDK derived jvms
EXTERN_WEAK int JLI_Launch();

int jvm_match() {
  return JLI_Launch ? 1 : 0;
}

int jvm_get_version(UNUSED semver_t *jvm_version_out) {
  return jvm_match();
}

int jvm_get_version_string(UNUSED char *out, UNUSED size_t out_max_len) {
  return jvm_match();
}

env_t *jvm_inject_envs(arena_t *arena, const char *package_path) {
  if (!arena || !package_path) {
    return NULL;
  }

  const char *java_agent_path =
      arena_str_concat(arena, package_path, "/", DATADOG_JAVA_AGENT, NULL);
  // check if the java agent path is valid
  if (!java_agent_path || access(java_agent_path, F_OK) == -1) {
    DD_LOG_ERROR("java agent missing not found in %s", java_agent_path);
    return NULL;
  }

  const char *jvm_options = arena_str_concat(
      arena, "-javaagent:", java_agent_path,
      " -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh "
      "%p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log "
      "-XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\"",
      NULL
  );

  const char *prev_env_value = getenv(ENV_JAVA_TOOL_OPTIONS);
  const char *new_env_value;
  if (prev_env_value && strlen(prev_env_value) > 0) {
    size_t total_len = strlen(prev_env_value) + strlen(jvm_options) + 1;  // +1 for the space
    if (total_len >= 1024) {
      DD_LOG_ERROR("environment variable exceeds the maximum allowed length of 1024 bytes");
      return NULL;
    }

    new_env_value = arena_str_concat(arena, prev_env_value, " ", jvm_options, NULL);
  } else {
    new_env_value = jvm_options;
  }

  // TODO: consider 2nd limit of 64 key value pairs within the environment variable for Java 8

  env_t *envs = NULL;
  if (!envs_add(&envs, arena, ENV_JAVA_TOOL_OPTIONS, new_env_value)) {
    DD_LOG_ERROR("failed to set JAVA_TOOL_OPTIONS");
    return NULL;
  }

  return envs;
}

void jvm_inject() {
  uint8_t envs_buffer[ENVS_ARENA_SIZE] = {0};
  arena_t envs_arena = arena_new(envs_buffer, sizeof(envs_buffer));
  env_t *envs = NULL;

  char package_path_buf[PATH_MAX] = {0};
  char *package_path = language_package_path(
      package_path_buf, "datadog-apm-library-java", DATADOG_JAVA_AGENT,
      (const char *[]){"java", NULL}
  );

  if (!package_path) {
    DD_LOG_INFO("Java package path not found; aborting injection");
    goto jvm_inject_end;
  }

  envs = jvm_inject_envs(&envs_arena, package_path);
  if (!envs) {
    DD_LOG_ERROR("failed to get Java environment variables");
    TELEMETRY_INCR("inject.anomaly", "reason:java_envs_error");
  }

jvm_inject_end:
  envs_injector_inject(envs);
}

language_operations const jvm_operations = {
    .codename = "jvm",
    .get_version_semver = jvm_get_version,
    .get_version_string = jvm_get_version_string,
    .is_match = jvm_match,
    .inject = jvm_inject,
};
