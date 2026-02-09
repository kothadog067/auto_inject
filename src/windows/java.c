#include <stdarg.h>
#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <wchar.h>
#include <windows.h>

#include <dd/inject.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/process.h>
#include <dd/strings.h>
#include <dd/telemetry.h>
#include <dd/version.h>

#include "../envar.h"

#include "java.h"
#include "jvm/cmdline.h"

// The JVM supports only 1024 characters for the JAVA_TOOL_OPTIONS environment variable
// https://bugs.openjdk.org/browse/JDK-8288483
#define ENV_MAX_SIZE 1024
#define DD_JAVA_AGENT_JAR "dd-java-agent.jar"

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

typedef errno_t (*putenv_s_t)(const char *varname, const char *value_string);

static version_tuple_t version = {.init = false};

void jvm_version_extraction(version_tuple_t *ver) {
  // TODO: implement
  ver->init = true;
}

const version_tuple_t *jvm_get_version(void) {
  if (!version.init) {
    jvm_version_extraction(&version);
  }
  return (const version_tuple_t *)&version;
}

// Check if Java instrumentation should be ignored based on arguments and environment variables
static bool should_ignore_java_instrumentation(void) {
  // Check command line arguments
  args_t *args = process_get_args();
  if (args == NULL) {
    DD_LOG_ERROR("Unable to read program arguments, skipping java instrumentation");
    return true;
  }

  // Process wide character arguments directly
  for (int i = 0; i < args->argc; i++) {
    const char *arg = args->argv[i];

    // Check for built-in arguments that should be ignored
    if (strcmp(arg, "-version") == 0 || strcmp(arg, "-Xshare:dump") == 0 ||
        strcmp(arg, "/usr/share/ca-certificates-java/ca-certificates-java.jar") == 0) {
      DD_LOG_INFO("Ignoring Java instrumentation due to built-in argument");
      return true;
    }

    // Check if javaagent is already present
    if (strncmp(arg, "-javaagent:", sizeof("-javaagent:") - 1) == 0 &&
        strstr(arg, DD_JAVA_AGENT_JAR) != NULL) {
      DD_LOG_INFO("Ignoring Java instrumentation - already instrumented with javaagent");
      return true;
    }
  }

  // Check environment variables for javaagent
  const char *tool_option_envs[] = {"JAVA_TOOL_OPTIONS", "_JAVA_OPTIONS", "JDK_JAVA_OPTIONS",
                                    "JAVA_OPTIONS",      "CATALINA_OPTS", "JDPA_OPTS"};

  for (size_t i = 0; i < ARRAY_LENGTH(tool_option_envs); i++) {
    char env_value[ENV_MAX_SIZE] = {0};
    if (GetEnvironmentVariableA(tool_option_envs[i], env_value, ENV_MAX_SIZE) > 0) {
      if (strstr(env_value, "-javaagent:") != NULL &&
          strstr(env_value, DD_JAVA_AGENT_JAR) != NULL) {
        DD_LOG_INFO(
            "Ignoring Java instrumentation - already instrumented in environment variable %s",
            tool_option_envs[i]
        );
        return true;
      }
    }
  }

  return false;
}

// Check if DD_INJECT_FORCE environment variable is set to allow injection
static bool is_inject_force_enabled(void) {
  char inject_force[32] = {0};
  DWORD len = GetEnvironmentVariableA("DD_INJECT_FORCE", inject_force, sizeof(inject_force));
  if (len > 0 && len < sizeof(inject_force)) {
    return strcmp(inject_force, "1") == 0 || strcmp(inject_force, "true") == 0;
  }
  return false;
}

bool instrument_java(void) {
  DD_LOG_INFO("Instrumenting Java");

  // Check if instrumentation should be ignored
  if (should_ignore_java_instrumentation()) {
    DD_LOG_INFO("Java instrumentation skipped");
    return true;
  }

  char package_path[MAX_PATH] = {0};

  if (!language_package_path(package_path, "java", DD_JAVA_AGENT_JAR, NULL)) {
    return false;
  }

  char original_java_tool_options[ENV_MAX_SIZE] = {0};
  GetEnvironmentVariableA("JAVA_TOOL_OPTIONS", original_java_tool_options, ENV_MAX_SIZE);

  char javaagent_path[MAX_PATH] = {0};
  if (!snprintf_safer(javaagent_path, MAX_PATH, "%s\\" DD_JAVA_AGENT_JAR, package_path)) {
    return false;
  }

  // Block instrumentation for Java versions > MAX_JAVA_VERSION_SUPPORTED unless DD_INJECT_FORCE is
  // set to 1 or true
  const version_tuple_t *jvm_version = jvm_get_version();
  if (jvm_version && jvm_version->init) {
    unsigned int max_version_supported_int = get_max_java_version_supported();
    if (jvm_version->semver.major > max_version_supported_int) {
      if (!is_inject_force_enabled()) {
        DD_LOG_ERROR(
            "Java version %s is greater than maximum supported version %u and is not supported. "
            "Set DD_INJECT_FORCE=1 to allow instrumentation of unsupported versions.",
            jvm_version->string, max_version_supported_int
        );
        return false;
      }
      DD_LOG_INFO(
          "Java version %s exceeds maximum supported version %u, but instrumentation allowed via "
          "DD_INJECT_FORCE",
          jvm_version->string, max_version_supported_int
      );
    }
  }

  // --enable-native-access flag is only added if Java version is >= 24.0.0
  bool should_add_native_access_flag = false;
  if (jvm_version && jvm_version->init) {
    semver_t java24 = {24, 0, 0};
    semver_t jvm_semver = jvm_version->semver;
    if (semver_compare(&jvm_semver, &java24) >= 0) {
      should_add_native_access_flag = true;
    }
  }

  // TODO register crash uploader and oome notifier
  char updated_java_tool_options[ENV_MAX_SIZE] = {0};

  const char *native_access_flag =
      should_add_native_access_flag ? "--enable-native-access=ALL-UNNAMED " : "";

  if (original_java_tool_options[0] != '\0') {
    if (!snprintf_safer(
            updated_java_tool_options, ENV_MAX_SIZE,
            "%s %s-javaagent:%s -XX:+IgnoreUnrecognizedVMOptions", original_java_tool_options,
            native_access_flag, javaagent_path
        )) {
      return false;
    }
  } else {
    if (!snprintf_safer(
            updated_java_tool_options, ENV_MAX_SIZE,
            "%s-javaagent:%s -XX:+IgnoreUnrecognizedVMOptions", native_access_flag, javaagent_path
        )) {
      return false;
    }
  }

  if (!SetEnvironmentVariableA("JAVA_TOOL_OPTIONS", updated_java_tool_options)) {
    DD_LOG_ERROR("Failed to set JAVA_TOOL_OPTIONS environment variable in static CRT");
    return false;
  }

  DD_LOG_INFO("Java instrumentation completed");
  return true;
}

bool jvm_match(void) {
  const char *progname = process_exe();
  if (progname == NULL) {
    return 0;
  }

  return _stricmp(progname, "java.exe") == 0;
}

void jvm_inject(void) {
  if (instrument_java()) {
    TELEMETRY_INCR("inject.success");
  }
}

language_operations const jvm_operations = {
    .codename = "jvm",
    .get_version = jvm_get_version,
    .is_match = jvm_match,
    .inject = jvm_inject,
    .update_workload_selection = jvm_populate_evaluators
};
