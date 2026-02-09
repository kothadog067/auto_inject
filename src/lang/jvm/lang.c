#define _GNU_SOURCE
#include <ctype.h>
#include <link.h>
#include <stdio.h>
#include "cmdline.h"

#include "jvm.h"
#include "version.h"

#include <dd/arena_str.h>
#include <dd/crashtracker.h>
#include <dd/log.h>
#include <dd/platform.h>
#include <dd/process.h>
#include <dd/telemetry.h>
#include <dd/version.h>

#include "../envar.h"

#define ENV_JAVA_TOOL_OPTIONS "JAVA_TOOL_OPTIONS"
#define DATADOG_JAVA_AGENT "dd-java-agent.jar"
#define ENVS_ARENA_SIZE 65536  // 64KiB
#define JAVA_AGENT_OPT "-javaagent:"

// Default maximum supported Java version. Can be overridden via DD_JAVA_MAX_VERSION_SUPPORTED env
// var. Versions greater than MAX_JAVA_VERSION_SUPPORTED will be blocked unless DD_INJECT_FORCE is
// set to 1 or true. Update this default value when new Java versions are officially supported.
#define MAX_JAVA_VERSION_SUPPORTED_DEFAULT 25

static unsigned int get_max_java_version_supported(void) {
  static unsigned int max_version = 0;
  if (max_version == 0) {
    GET_ENVAR_UINT_OR_DEFAULT(
        max_version, "DD_JAVA_MAX_VERSION_SUPPORTED", MAX_JAVA_VERSION_SUPPORTED_DEFAULT
    );
  }
  return max_version;
}

// This should be available in all OpenJDK/OracleJDK derived jvms
EXTERN_WEAK int JLI_Launch();
extern char **environ;
static version_tuple_t version = {.init = false};

const char *ignore_args[] = {
    "-version",
    "-Xshare:dump",
    "/usr/share/ca-certificates-java/ca-certificates-java.jar",
};

const char *tool_option_envs[] = {
    "JAVA_TOOL_OPTIONS", "_JAVA_OPTIONS", "JDK_JAVA_OPTIONS",
    "JAVA_OPTIONS",      "CATALINA_OPTS", "JDPA_OPTS",
};

bool jvm_match() {
  DD_STAGE(JVM_MATCH);

  // Reset version state
  version = (version_tuple_t){0};

  if (!JLI_Launch) {
    return false;
  }

  jvm_version_extraction(&version);
  DD_LOG_DEBUG("finished version extraction");
  return true;
}

const version_tuple_t *jvm_get_version(void) {
  if (!version.init) {
    jvm_version_extraction(&version);
  }
  return (const version_tuple_t *)&version;
}

bool is_ignore_arg(const char *arg) {
  for (size_t i = 0; i < ARRAY_LENGTH(ignore_args); i++) {
    if (strcmp(arg, ignore_args[i]) == 0) {
      return true;
    }
  }

  return false;
}

bool is_tool_option_env(const char *env_name, size_t env_name_len) {
  for (size_t i = 0; i < ARRAY_LENGTH(tool_option_envs); i++) {
    if (strncmp(env_name, tool_option_envs[i], env_name_len) == 0) {
      return true;
    }
  }
  return false;
}

static const char *get_option_if_not_present(
    const char *env_value,
    const char *option_name,
    const char *option_value
) {
  if (!env_value || !strstr(env_value, option_name)) {
    return option_value;
  }
  return "";
}

bool jvm_inject_ignore() {
  args_t *args = process_get_args();
  if (!args) {
    DD_LOG_INFO("failed to get process arguments");
    return true;
  }

  for (int i = 0; i < args->argc; i++) {
    if (args->argv[i] && is_ignore_arg(args->argv[i])) {
      DD_LOG_INFO("argument %s is in the ignore list", args->argv[i]);
      return true;
    }

    // don't instrument if javaagent is already on command line
    if (strncmp(args->argv[i], JAVA_AGENT_OPT, sizeof(JAVA_AGENT_OPT) - 1) == 0 &&
        strstr(args->argv[i], DATADOG_JAVA_AGENT) != NULL) {
      DD_LOG_INFO("java agent is already on command line");
      return true;
    }
  }

  char **envs = environ;
  for (int i = 0; envs[i] != NULL; i++) {
    char *env_str = envs[i];
    char *equals_pos = strchr(env_str, '=');

    if (equals_pos == NULL) {
      continue;
    }

    // Calculate name length and get value pointer
    size_t env_name_len = (size_t)(equals_pos - env_str);
    char *env_value = equals_pos + 1;

    if (env_value[0] == '\0') {
      DD_LOG_INFO("environment variable %s is empty", env_str);
      continue;
    }

    if (is_tool_option_env(env_str, env_name_len)) {
      if (strstr(env_value, JAVA_AGENT_OPT) != NULL &&
          strstr(env_value, DATADOG_JAVA_AGENT) != NULL) {
        DD_LOG_INFO("java agent is already on environment variable %s", env_str);
        return true;
      }
    }
  }

  return false;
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

  const version_tuple_t *jvm_version = jvm_get_version();
  const char *prev_env_value = getenv(ENV_JAVA_TOOL_OPTIONS);

  const char *on_error_option = get_option_if_not_present(
      prev_env_value, "-XX:OnError", " -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\""
  );
  const char *out_of_memory_error_option = get_option_if_not_present(
      prev_env_value, "-XX:OnOutOfMemoryError",
      " -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""
  );

  const char *jvm_options = arena_str_concat(
      arena, "-javaagent:", java_agent_path, " -XX:+IgnoreUnrecognizedVMOptions", on_error_option,
      " -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log", out_of_memory_error_option, NULL
  );

  semver_t java24 = {24, 0, 0};
  if (jvm_version && jvm_version->init && semver_compare(&jvm_version->semver, &java24) >= 0) {
    jvm_options = arena_str_concat(arena, "--enable-native-access=ALL-UNNAMED ", jvm_options, NULL);
  }

  env_t *envs = NULL;
  if (!envs_merge(&envs, arena, ENV_JAVA_TOOL_OPTIONS, jvm_options, " ", ENV_APPEND, 1024)) {
    DD_LOG_ERROR("failed to set JAVA_TOOL_OPTIONS");
    return NULL;
  }

  return envs;
}

void jvm_inject() {
  DD_STAGE(JVM_INJECT);

  uint8_t envs_buffer[ENVS_ARENA_SIZE] = {0};
  arena_t envs_arena = arena_new(envs_buffer, sizeof(envs_buffer));
  env_t *envs = NULL;

  char package_path_buf[PATH_MAX] = {0};
  char *package_path = language_package_path(
      package_path_buf, "datadog-apm-library-java", DATADOG_JAVA_AGENT,
      (const char *[]){"java", NULL}
  );

  if (!package_path) {
    DD_LOG_INFO("java package path not found; aborting injection");
    goto jvm_inject_end;
  }

  if (jvm_inject_ignore()) {
    DD_LOG_INFO("java injection ignored due to existing javaagent or ignore conditions");
    goto jvm_inject_end;
  }

  // Block instrumentation for Java versions > MAX_JAVA_VERSION_SUPPORTED unless DD_INJECT_FORCE is
  // set to 1 or true
  const version_tuple_t *jvm_version = jvm_get_version();
  if (jvm_version && jvm_version->init) {
    unsigned int max_version_supported_int = get_max_java_version_supported();
    if (jvm_version->semver.major > max_version_supported_int) {
      const char *inject_force = getenv("DD_INJECT_FORCE");
      bool force_enabled = inject_force != NULL &&
                           (strcmp(inject_force, "1") == 0 || strcmp(inject_force, "true") == 0);

      if (!force_enabled) {
        DD_LOG_ERROR(
            "Java version %s is greater than maximum supported version %u and is not supported."
            "Set DD_INJECT_FORCE=1 to allow instrumentation of unsupported versions.",
            jvm_version->string, max_version_supported_int
        );
        goto jvm_inject_end;
      }
      DD_LOG_INFO(
          "Java version %s exceeds maximum supported version %u, but instrumentation allowed via "
          "DD_INJECT_FORCE",
          jvm_version->string, max_version_supported_int
      );
    }
  }

  envs = jvm_inject_envs(&envs_arena, package_path);
  if (!envs) {
    DD_LOG_ERROR("failed to get java environment variables");
    TELEMETRY_INCR("inject.anomaly", "reason:java_envs_error");
  }

jvm_inject_end:
  envs_injector_inject(envs);
}

language_operations const jvm_operations = {
    .codename = "jvm",
    .get_version = jvm_get_version,
    .is_match = jvm_match,
    .inject = jvm_inject,
    .update_workload_selection = jvm_populate_evaluators
};
