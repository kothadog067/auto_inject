#include <stdarg.h>
#include <stdbool.h>
#include <stdio.h>
#include <string.h>
#include <wchar.h>
#include <windows.h>

#include <dd/inject.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/process.h>
#include <dd/strings.h>

#include "java.h"

// The JVM supports only 1024 characters for the JAVA_TOOL_OPTIONS environment variable
// https://bugs.openjdk.org/browse/JDK-8288483
#define ENV_MAX_SIZE 1024
#define DD_JAVA_AGENT_JAR "dd-java-agent.jar"

typedef errno_t (*putenv_s_t)(const char *varname, const char *value_string);

static bool set_crt_env(const char *name, const char *value) {
  // We can assume that ucrtbase.dll is initialized because we transitively depend on it
  // through shell32.dll. It makes it safe to call _putenv_s.
  HMODULE crt = GetModuleHandleA("ucrtbase.dll");
  if (!crt) {
    DD_LOG_ERROR("Failed to get ucrtbase.dll");
    return false;
  }

  putenv_s_t putenv_s = (putenv_s_t)GetProcAddress(crt, "_putenv_s");
  if (!putenv_s) {
    DD_LOG_ERROR("Failed to get _putenv_s");
    return false;
  }

  return putenv_s(name, value) == 0;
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

  for (int i = 0; i < ARRAY_LENGTH(tool_option_envs); i++) {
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

bool instrument_java(void) {
  DD_LOG_INFO("Instrumenting Java");

  // Check if instrumentation should be ignored
  if (should_ignore_java_instrumentation()) {
    DD_LOG_INFO("Java instrumentation skipped");
    return true;
  }

  char package_path[MAX_PATH] = {0};

  if (!language_package_path(package_path, "java", "version", NULL)) {
    return false;
  }

  char original_java_tool_options[ENV_MAX_SIZE] = {0};
  GetEnvironmentVariableA("JAVA_TOOL_OPTIONS", original_java_tool_options, ENV_MAX_SIZE);

  char javaagent_path[MAX_PATH] = {0};
  if (!snprintf_safer(javaagent_path, MAX_PATH, "%s\\" DD_JAVA_AGENT_JAR, package_path)) {
    return false;
  }

  // TODO register crash uploader and oome notifier
  char updated_java_tool_options[ENV_MAX_SIZE] = {0};
  if (!snprintf_safer(
          updated_java_tool_options, ENV_MAX_SIZE,
          "%s -javaagent:%s -XX:+IgnoreUnrecognizedVMOptions", original_java_tool_options,
          javaagent_path
      )) {
    return false;
  }

  bool success = true;

  if (!set_crt_env("JAVA_TOOL_OPTIONS", updated_java_tool_options)) {
    DD_LOG_ERROR("Failed to set JAVA_TOOL_OPTIONS environment variable in dynamic CRT");
    success = false;
  }

  if (!SetEnvironmentVariableA("JAVA_TOOL_OPTIONS", updated_java_tool_options)) {
    DD_LOG_ERROR("Failed to set JAVA_TOOL_OPTIONS environment variable in static CRT");
    success = false;
  }

  DD_LOG_INFO("Java instrumentation completed");
  return success;
}
