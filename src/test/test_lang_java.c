#define _GNU_SOURCE

#include <dd/arena.h>
#include <dd/envs_injector.h>
#include <dd/platform.h>
#include <dd/process.h>

#include "../lang/jvm/jvm.h"

#include "test.h"
#include "utils.h"

env_t *jvm_inject_envs(arena_t *arena, const char *package_path);
bool jvm_inject_ignore();

static char *create_fake_java_agent_jar(void) {
  char *tmp_path = malloc(strlen(TESTS_TEMP_DIR) + strlen("dd-java-agent.jar") + 2);
  sprintf(tmp_path, "%s/%s", TESTS_TEMP_DIR, "dd-java-agent.jar");

  FILE *fptr = fopen(tmp_path, "w");
  if (!fptr) {
    free(tmp_path);
    return NULL;
  }
  fclose(fptr);

  return tmp_path;
}

struct lang_jvm {
  char c;
};

UTEST_F_SETUP(lang_jvm) {
  SUPRESS_UNUSED_WARNING();
  platform_init(NULL);
}

UTEST_F_TEARDOWN(lang_jvm) {
  SUPRESS_UNUSED_WARNING();
}

UTEST_F(lang_jvm, java_language_support) {
  SUPRESS_UNUSED_WARNING();

  // create fake JAR file for testing
  char *tmp_path = create_fake_java_agent_jar();
  ASSERT_NE((intptr_t)tmp_path, (intptr_t)NULL);

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  env_t *envs = jvm_inject_envs(&arena, TESTS_TEMP_DIR);

  ASSERT_EQ(envs_count(envs), (size_t)1);

  const char *constant_tool_options =
      "-XX:+IgnoreUnrecognizedVMOptions "
      "-XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" "
      "-XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log "
      "-XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\"";

  char expected_java_tool_options[1024];
  snprintf(
      expected_java_tool_options, sizeof(expected_java_tool_options), "-javaagent:%s %s", tmp_path,
      constant_tool_options
  );

  struct {
    const char *name;
    const char *value;
  } env_expected = {"JAVA_TOOL_OPTIONS", expected_java_tool_options};

  free(tmp_path);

  EXPECT_STREQ(env_expected.name, envs->name);
  EXPECT_STREQ(env_expected.value, envs->value);
}

UTEST_F(lang_jvm, java_on_out_of_memory_error_option_set) {
  SUPRESS_UNUSED_WARNING();

  setenv("JAVA_TOOL_OPTIONS", "-XX:OnOutOfMemoryError=\"foo\"", 1);

  // create fake JAR file for testing
  char *tmp_path = create_fake_java_agent_jar();
  ASSERT_NE((intptr_t)tmp_path, (intptr_t)NULL);

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  env_t *envs = jvm_inject_envs(&arena, TESTS_TEMP_DIR);
  unsetenv("JAVA_TOOL_OPTIONS");

  ASSERT_EQ(envs_count(envs), (size_t)1);

  const char *constant_tool_options =
      "-XX:+IgnoreUnrecognizedVMOptions "
      "-XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" "
      "-XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log";

  char expected_java_tool_options[1024];
  snprintf(
      expected_java_tool_options, sizeof(expected_java_tool_options),
      "-XX:OnOutOfMemoryError=\"foo\" -javaagent:%s %s", tmp_path, constant_tool_options
  );

  struct {
    const char *name;
    const char *value;
  } env_expected = {"JAVA_TOOL_OPTIONS", expected_java_tool_options};

  free(tmp_path);

  EXPECT_STREQ(env_expected.name, envs->name);
  EXPECT_STREQ(env_expected.value, envs->value);
}

UTEST_F(lang_jvm, java_on_error_option_set) {
  SUPRESS_UNUSED_WARNING();

  setenv("JAVA_TOOL_OPTIONS", "-XX:OnError=\"foo\"", 1);

  // create fake JAR file for testing
  char *tmp_path = create_fake_java_agent_jar();
  ASSERT_NE((intptr_t)tmp_path, (intptr_t)NULL);

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  env_t *envs = jvm_inject_envs(&arena, TESTS_TEMP_DIR);
  unsetenv("JAVA_TOOL_OPTIONS");

  ASSERT_EQ(envs_count(envs), (size_t)1);

  const char *constant_tool_options =
      "-XX:+IgnoreUnrecognizedVMOptions "
      "-XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log "
      "-XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\"";

  char expected_java_tool_options[1024];
  snprintf(
      expected_java_tool_options, sizeof(expected_java_tool_options),
      "-XX:OnError=\"foo\" -javaagent:%s %s", tmp_path, constant_tool_options
  );

  struct {
    const char *name;
    const char *value;
  } env_expected = {"JAVA_TOOL_OPTIONS", expected_java_tool_options};

  free(tmp_path);

  EXPECT_STREQ(env_expected.name, envs->name);
  EXPECT_STREQ(env_expected.value, envs->value);
}

UTEST_F(lang_jvm, java_missing_jar) {
  SUPRESS_UNUSED_WARNING();

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  // Test with path that doesn't contain dd-java-agent.jar
  env_t *envs = jvm_inject_envs(&arena, "/nonexistent/path");

  ASSERT_EQ((intptr_t)envs, (intptr_t)NULL);  // should return null when the jar is missing
}

UTEST_F(lang_jvm, no_ignore_conditions_met) {
  SUPRESS_UNUSED_WARNING();

  args_t args = {
      .argc = 3, .argv = (char *[]){(char *)"java", (char *)"-jar", (char *)"MyApp.jar", NULL}
  };
  set_process_args(args);

  setenv("FOO", "BAR", 1);
  ASSERT_FALSE(jvm_inject_ignore());
  unsetenv("FOO");
}

UTEST_F(lang_jvm, set_empty_env_variable) {
  SUPRESS_UNUSED_WARNING();

  args_t args = {
      .argc = 3, .argv = (char *[]){(char *)"java", (char *)"-jar", (char *)"MyApp.jar", NULL}
  };
  set_process_args(args);

  setenv("FOO", "", 1);
  ASSERT_FALSE(jvm_inject_ignore());
  unsetenv("FOO");
}

UTEST_F(lang_jvm, ignore_version_arg) {
  SUPRESS_UNUSED_WARNING();

  args_t args = {.argc = 2, .argv = (char *[]){(char *)"java", (char *)"-version", NULL}};
  set_process_args(args);

  ASSERT_TRUE(jvm_inject_ignore());
}

UTEST_F(lang_jvm, ignore_share_dump_arg) {
  SUPRESS_UNUSED_WARNING();

  args_t args = {.argc = 2, .argv = (char *[]){(char *)"java", (char *)"-Xshare:dump", NULL}};
  set_process_args(args);

  ASSERT_TRUE(jvm_inject_ignore());
}

UTEST_F(lang_jvm, ignore_certificate_jar_arg) {
  SUPRESS_UNUSED_WARNING();

  args_t args = {
      .argc = 2,
      .argv = (char *[]){(char *)"java",
                         (char *)"/usr/share/ca-certificates-java/ca-certificates-java.jar", NULL}
  };
  set_process_args(args);

  ASSERT_TRUE(jvm_inject_ignore());
}

UTEST_F(lang_jvm, javaagent_set) {
  SUPRESS_UNUSED_WARNING();

  args_t args = {
      .argc = 4,
      .argv = (char *[]){(char *)"java", (char *)"-javaagent:/lib/dd/dd-java-agent.jar",
                         (char *)"-jar", (char *)"Foo.jar", NULL}
  };
  set_process_args(args);
  ASSERT_TRUE(jvm_inject_ignore());
}

UTEST_F(lang_jvm, java_tool_option_envs) {
  SUPRESS_UNUSED_WARNING();

  args_t args = {
      .argc = 3, .argv = (char *[]){(char *)"java", (char *)"-jar", (char *)"Foo.jar", NULL}
  };
  set_process_args(args);

  // agent in env var, so should not inject
  setenv("JAVA_TOOL_OPTIONS", "-javaagent:/lib/dd/dd-java-agent.jar", 1);
  ASSERT_TRUE(jvm_inject_ignore());
  unsetenv("JAVA_TOOL_OPTIONS");

  // no agent in env var, so should inject
  setenv("JAVA_TOOL_OPTIONS", "-foo", 1);
  ASSERT_FALSE(jvm_inject_ignore());
  unsetenv("JAVA_TOOL_OPTIONS");

  setenv("_JAVA_OPTIONS", "-javaagent:/lib/dd/dd-java-agent.jar", 1);
  ASSERT_TRUE(jvm_inject_ignore());
  unsetenv("_JAVA_OPTIONS");

  setenv("_JAVA_OPTIONS", "-foo", 1);
  ASSERT_FALSE(jvm_inject_ignore());
  unsetenv("_JAVA_OPTIONS");

  setenv("JDK_JAVA_OPTIONS", "-javaagent:/lib/dd/dd-java-agent.jar", 1);
  ASSERT_TRUE(jvm_inject_ignore());
  unsetenv("JDK_JAVA_OPTIONS");

  setenv("JDK_JAVA_OPTIONS", "-foo", 1);
  ASSERT_FALSE(jvm_inject_ignore());
  unsetenv("JDK_JAVA_OPTIONS");

  setenv("JAVA_OPTIONS", "-javaagent:/lib/dd/dd-java-agent.jar", 1);
  ASSERT_TRUE(jvm_inject_ignore());
  unsetenv("JAVA_OPTIONS");

  setenv("JAVA_OPTIONS", "-foo", 1);
  ASSERT_FALSE(jvm_inject_ignore());
  unsetenv("JAVA_OPTIONS");

  setenv("CATALINA_OPTS", "-javaagent:/lib/dd/dd-java-agent.jar", 1);
  ASSERT_TRUE(jvm_inject_ignore());
  unsetenv("CATALINA_OPTS");

  setenv("CATALINA_OPTS", "-foo", 1);
  ASSERT_FALSE(jvm_inject_ignore());
  unsetenv("CATALINA_OPTS");

  setenv("JDPA_OPTS", "-javaagent:/lib/dd/dd-java-agent.jar", 1);
  ASSERT_TRUE(jvm_inject_ignore());
  unsetenv("JDPA_OPTS");

  setenv("JDPA_OPTS", "-foo", 1);
  ASSERT_FALSE(jvm_inject_ignore());
  unsetenv("JDPA_OPTS");
}
