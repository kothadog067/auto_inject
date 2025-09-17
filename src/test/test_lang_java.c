#define _GNU_SOURCE

#include <dd/arena.h>
#include <dd/envs_injector.h>
#include <dd/platform.h>

#include "../lang/jvm/jvm.h"

#include "test.h"
#include "utils.h"
#include <dd/log.h>

env_t *jvm_inject_envs(arena_t *arena, const char *package_path);

struct lang_jvm {
  char c;
};

UTEST_F_SETUP(lang_jvm) {
  SUPRESS_UNUSED_WARNING();
  platform_init();
}

UTEST_F_TEARDOWN(lang_jvm) {
  SUPRESS_UNUSED_WARNING();
}

UTEST_F(lang_jvm, java_language_support) {
  SUPRESS_UNUSED_WARNING();

  // create fake JAR file for testing
  char *tmp_path = malloc(strlen(TESTS_TEMP_DIR) + strlen("dd-java-agent.jar") + 2);
  sprintf(tmp_path, "%s/%s", TESTS_TEMP_DIR, "dd-java-agent.jar");

  FILE *fptr = fopen(tmp_path, "w");
  ASSERT_NE((intptr_t)fptr, (intptr_t)NULL);
  fclose(fptr);

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  env_t *envs = jvm_inject_envs(&arena, TESTS_TEMP_DIR);

  ASSERT_EQ(envs_count(envs), (size_t)1);

  const char *constant_tool_options = 
      "-XX:+IgnoreUnrecognizedVMOptions "
      "-XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" "
      "-XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log "
      "-XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\"";

  char* expected_java_tool_options = malloc(strlen("-javaagent:") + strlen(tmp_path) + strlen(constant_tool_options) + 1);
  sprintf(expected_java_tool_options, "-javaagent:%s %s", tmp_path, constant_tool_options);

  struct {
    const char *name;
    const char *value;
  } env_expected = {"JAVA_TOOL_OPTIONS", expected_java_tool_options};

  EXPECT_STREQ(env_expected.name, envs->name);
  EXPECT_STREQ(env_expected.value, envs->value);
}

UTEST_F(lang_jvm, java_missing_jar) {
  SUPRESS_UNUSED_WARNING();

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  // Test with path that doesn't contain dd-java-agent.jar
  env_t *envs = jvm_inject_envs(&arena, "/nonexistent/path");

  ASSERT_EQ((intptr_t)envs,(intptr_t)NULL); // should return null when the jar is missing
}
