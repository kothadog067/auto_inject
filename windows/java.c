#include <windows.h>

#include "dd/log.h"
#include "dd/strings.h"
#include "java.h"
#include "languages.h"

#define ENV_MAX_SIZE 2048

bool instrument_java() {
  DD_LOG_INFO("Instrumenting Java");
  char package_path[MAX_PATH] = {0};

  if (!language_package_path(package_path, "java", "version")) {
    return false;
  }

  char original_java_tool_options[ENV_MAX_SIZE] = {0};
  GetEnvironmentVariableA("JAVA_TOOL_OPTIONS", original_java_tool_options,
                          ENV_MAX_SIZE);

  char javaagent_path[MAX_PATH] = {0};
  if (!snprintf_safer(javaagent_path, MAX_PATH, "%s\\dd-java-agent.jar",
                      package_path)) {
    return false;
  }

  // TODO register crash uploader and oome notifier
  char updated_java_tool_options[ENV_MAX_SIZE] = {0};
  if (!snprintf_safer(updated_java_tool_options, ENV_MAX_SIZE,
                      "%s -javaagent:%s -XX:+IgnoreUnrecognizedVMOptions",
                      original_java_tool_options, javaagent_path)) {
    return false;
  }

  SetEnvironmentVariableA("JAVA_TOOL_OPTIONS", updated_java_tool_options);

  return true;
}
