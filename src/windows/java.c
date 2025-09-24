#include <stdarg.h>
#include <stdbool.h>
#include <stdio.h>
#include <string.h>
#include <wchar.h>
#include <windows.h>

#include <dd/log.h>
#include <dd/strings.h>

#include "java.h"
#include "languages.h"

// The JVM supports only 1024 characters for the JAVA_TOOL_OPTIONS environment variable
// https://bugs.openjdk.org/browse/JDK-8288483
#define ENV_MAX_SIZE 1024
#define DD_JAVA_AGENT_JAR "dd-java-agent.jar"

// Helper function to check if a wide string contains a substring
static bool wstring_contains(const wchar_t *haystack, const wchar_t *needle) {
  return wcsstr(haystack, needle) != NULL;
}

// Helper function to check if a wide string starts with a prefix
static bool wstring_starts_with(const wchar_t *str, const wchar_t *prefix) {
  return wcsncmp(str, prefix, wcslen(prefix)) == 0;
}

// Helper function to check if an ANSI string contains a substring
static bool string_contains(const char *haystack, const char *needle) {
  return strstr(haystack, needle) != NULL;
}

// Can't use CommandLineToArgvW because we are restricted to KERNEL32.dll
// Implement our own command line to argv inspired from WINE (<TBD>)
static LPWSTR *cmdline_to_argv(LPWSTR cmdline, int *argc) {
  return NULL;
}

// Check if Java instrumentation should be ignored based on arguments and environment variables
static bool should_ignore_java_instrumentation(void) {
  // Check command line arguments
  int argc;
  LPWSTR *argv = cmdline_to_argv(GetCommandLineW(), &argc);

  if (argv != NULL) {
    // Process wide character arguments directly
    for (int i = 0; i < argc; i++) {
      wchar_t *arg = argv[i];

      // Check for built-in arguments that should be ignored
      if (wcscmp(arg, L"-version") == 0 || wcscmp(arg, L"-Xshare:dump") == 0 ||
          wcscmp(arg, L"/usr/share/ca-certificates-java/ca-certificates-java.jar") == 0) {
        DD_LOG_INFO("Ignoring Java instrumentation due to built-in argument");
        LocalFree(argv);
        return true;
      }

      // Check if javaagent is already present
      if (wstring_starts_with(arg, L"-javaagent:") &&
          wstring_contains(arg, L"" DD_JAVA_AGENT_JAR "")) {
        DD_LOG_INFO("Ignoring Java instrumentation - already instrumented with javaagent");
        LocalFree(argv);
        return true;
      }
    }
    LocalFree(argv);
  }

  // Check environment variables for javaagent
  const char *tool_option_envs[] = {"JAVA_TOOL_OPTIONS", "_JAVA_OPTIONS", "JDK_JAVA_OPTIONS",
                                    "JAVA_OPTIONS",      "CATALINA_OPTS", "JDPA_OPTS"};

  for (int i = 0; i < ARRAY_LENGTH(tool_option_envs); i++) {
    char env_value[ENV_MAX_SIZE] = {0};
    if (GetEnvironmentVariableA(tool_option_envs[i], env_value, ENV_MAX_SIZE) > 0) {
      if (string_contains(env_value, "-javaagent:") &&
          string_contains(env_value, DD_JAVA_AGENT_JAR)) {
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

  if (!language_package_path(package_path, "java", "version")) {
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

  return SetEnvironmentVariableA("JAVA_TOOL_OPTIONS", updated_java_tool_options);
}
