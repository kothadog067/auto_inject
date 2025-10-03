#define _GNU_SOURCE

#include <dd/arena.h>
#include <dd/envs_injector.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/platform.h>
#include <errno.h>
#include <sys/stat.h>

#include "../lang/nodejs/nodejs.h"

#include "../lang/nodejs/consts.h"
#include "test.h"
#include "utils.h"

env_t *nodejs_inject_envs(arena_t *arena, const char *package_path);
bool nodejs_inject_ignore();

struct lang_nodejs {
  char c;
};

typedef char node_api_basic_env[512];

// test cases are not running inside Node, so we need to mock the napi_get_node_version function
napi_node_version mock_node_version;
napi_status napi_get_node_version(node_api_basic_env fake_env, const napi_node_version **out) {
  (void)fake_env;
  *out = &mock_node_version;
  return napi_ok;
}


UTEST_F_SETUP(lang_nodejs) {
  SUPRESS_UNUSED_WARNING();
  platform_init();

  // create test directory structure once for all tests
  char node_modules_path[PATH_MAX];
  snprintf(node_modules_path, sizeof(node_modules_path), "%s/node_modules", TESTS_TEMP_DIR);

  char dd_trace_path[PATH_MAX];
  snprintf(dd_trace_path, sizeof(dd_trace_path), "%s/node_modules/dd-trace", TESTS_TEMP_DIR);

  // create node_modules directory (ignore EEXIST error)
  int result1 = mkdir(node_modules_path, 0700);
  if (result1 != 0 && errno != EEXIST) {
    DD_LOG_ERROR("failed to create node_modules directory: %s", node_modules_path);
  }

  // create dd-trace directory (ignore EEXIST error)
  int result2 = mkdir(dd_trace_path, 0700);
  if (result2 != 0 && errno != EEXIST) {
    DD_LOG_ERROR("failed to create dd-trace directory: %s", dd_trace_path);
  }

  // create init.js file (for --require)
  char init_js_path[PATH_MAX];
  snprintf(init_js_path, sizeof(init_js_path), "%s/node_modules/dd-trace/init.js", TESTS_TEMP_DIR);
  FILE *init_js = fopen(init_js_path, "w");
  ASSERT_NE((intptr_t)init_js, (intptr_t)NULL);
  fclose(init_js);
}

UTEST_F_TEARDOWN(lang_nodejs) {
  SUPRESS_UNUSED_WARNING();
  unsetenv("DD_NODEJS_EXPERIMENTAL_ESM");
}

void set_config(log_level level, log_sink sinks);
UTEST_F(lang_nodejs, inject_envs_v20_6_0) {
  SUPRESS_UNUSED_WARNING();
  set_config(LOG_DEBUG, LOG_SINK_STDOUT);

  // Set specific Node.js version for this test
  mock_node_version.major = 20;
  mock_node_version.minor = 6;
  mock_node_version.patch = 0;
  mock_node_version.release = 0;

  char expected_node_options_require[PATH_MAX];
  snprintf(expected_node_options_require, sizeof(expected_node_options_require), 
           "--require %s/node_modules/dd-trace/init.js", TESTS_TEMP_DIR);

  char expected_node_options_import[PATH_MAX];
  snprintf(expected_node_options_import, sizeof(expected_node_options_import), 
           "--import %s/node_modules/dd-trace/initialize.mjs", TESTS_TEMP_DIR);

  // 1 test for each ESM mode
  struct {
    bool esm;
    size_t envs_expected_count;
    struct {
      const char *name;
      const char *value;
    } env_expected;
  } tests[] = {
    // --require mode when ESM is disabled
    {false, 1, {"NODE_OPTIONS", expected_node_options_require}},
    // fallback to --require when initialize.mjs does not exist
    {true, 1, {"NODE_OPTIONS", expected_node_options_require}},
    // --import mode when initialize.mjs exists
    {true, 1, {"NODE_OPTIONS", expected_node_options_import}},
  };

  char initialize_mjs_path[PATH_MAX];
  snprintf(initialize_mjs_path, sizeof(initialize_mjs_path), "%s/node_modules/dd-trace/initialize.mjs", TESTS_TEMP_DIR);

  for (size_t i = 0; i < sizeof(tests) / sizeof(tests[0]); i++) {
    if (i == 2) {
      // create initialize.mjs file (for --import/--loader) for test case 2
      DD_LOG_DEBUG("creating initialize.mjs file: %s", initialize_mjs_path);
      FILE *initialize_mjs = fopen(initialize_mjs_path, "w");
      ASSERT_NE((intptr_t)initialize_mjs, (intptr_t)NULL);
      fclose(initialize_mjs);
    }

    setenv("DD_NODEJS_EXPERIMENTAL_ESM", tests[i].esm ? "1" : "0", 1);
    uint8_t buffer[65536] = {0};
    arena_t arena = arena_new(buffer, sizeof(buffer));

    env_t *envs = nodejs_inject_envs(&arena, TESTS_TEMP_DIR);

    ASSERT_EQ(envs_count(envs), tests[i].envs_expected_count);
    ASSERT_STREQ(tests[i].env_expected.name, envs->name);
    ASSERT_STREQ(tests[i].env_expected.value, envs->value);

    if (i == 2) {
      // remove initialize.mjs file
      int status = remove(initialize_mjs_path);
      ASSERT_EQ(status, 0);
    }
  }
}

UTEST_F(lang_nodejs, inject_envs_v20_0_0) {
  SUPRESS_UNUSED_WARNING();

  mock_node_version.major = 20;
  mock_node_version.minor = 0;
  mock_node_version.patch = 0;
  mock_node_version.release = 0;

  char expected_node_options_require[PATH_MAX];
  snprintf(expected_node_options_require, sizeof(expected_node_options_require), 
           "--require %s/node_modules/dd-trace/init.js", TESTS_TEMP_DIR);

  char expected_node_options_loader[PATH_MAX];
  snprintf(expected_node_options_loader, sizeof(expected_node_options_loader), 
           "--loader %s/node_modules/dd-trace/initialize.mjs", TESTS_TEMP_DIR);

  // 1 test for each ESM mode
  struct {
    bool esm;
    size_t envs_expected_count;
    struct {
      const char *name;
      const char *value;
    } env_expected;
  } tests[] = {
    {false, 1, {"NODE_OPTIONS", expected_node_options_require}},
    // fallback to --require when initialize.mjs does not exist
    {true, 1, {"NODE_OPTIONS", expected_node_options_require}},
    // --loader mode when initialize.mjs exists
    {true, 1, {"NODE_OPTIONS", expected_node_options_loader}},
  };

  char initialize_mjs_path[PATH_MAX];
  snprintf(initialize_mjs_path, sizeof(initialize_mjs_path), "%s/node_modules/dd-trace/initialize.mjs", TESTS_TEMP_DIR);

  for (size_t i = 0; i < sizeof(tests) / sizeof(tests[0]); i++) {
    if (i == 2) {
      // create initialize.mjs file (for --import/--loader) for test case 2
      DD_LOG_DEBUG("creating initialize.mjs file: %s", initialize_mjs_path);
      FILE *initialize_mjs = fopen(initialize_mjs_path, "w");
      ASSERT_NE((intptr_t)initialize_mjs, (intptr_t)NULL);
      fclose(initialize_mjs);
    }

    setenv("DD_NODEJS_EXPERIMENTAL_ESM", tests[i].esm ? "1" : "0", 1);
    uint8_t buffer[65536] = {0};
    arena_t arena = arena_new(buffer, sizeof(buffer));

    env_t *envs = nodejs_inject_envs(&arena, TESTS_TEMP_DIR);

    ASSERT_EQ(envs_count(envs), tests[i].envs_expected_count);
    ASSERT_STREQ(tests[i].env_expected.name, envs->name);
    ASSERT_STREQ(tests[i].env_expected.value, envs->value);

    if (i == 2) {
      // remove initialize.mjs file
      int status = remove(initialize_mjs_path);
      ASSERT_EQ(status, 0);
    }
  }
}

UTEST_F(lang_nodejs, inject_envs_v15_0_0) {
  SUPRESS_UNUSED_WARNING();

  mock_node_version.major = 15;
  mock_node_version.minor = 0;
  mock_node_version.patch = 0;
  mock_node_version.release = 0;

  char expected_node_options_require[PATH_MAX];
  snprintf(expected_node_options_require, sizeof(expected_node_options_require), 
           "--require %s/node_modules/dd-trace/init.js", TESTS_TEMP_DIR);

  // 1 test for each ESM mode
  struct {
    bool esm;
    size_t envs_expected_count;
    struct {
      const char *name;
      const char *value;
    } env_expected;
  } tests[] = {
    {false, 1, {"NODE_OPTIONS", expected_node_options_require}},
    {true, 1, {"NODE_OPTIONS", expected_node_options_require}},
  };

  for (size_t i = 0; i < sizeof(tests) / sizeof(tests[0]); i++) {
    setenv("DD_NODEJS_EXPERIMENTAL_ESM", tests[i].esm ? "1" : "0", 1);
    uint8_t buffer[65536] = {0};
    arena_t arena = arena_new(buffer, sizeof(buffer));

    env_t *envs = nodejs_inject_envs(&arena, TESTS_TEMP_DIR);

    ASSERT_EQ(envs_count(envs), tests[i].envs_expected_count);
    ASSERT_STREQ(tests[i].env_expected.name, envs->name);
    ASSERT_STREQ(tests[i].env_expected.value, envs->value);
  }
}

UTEST_F(lang_nodejs, ignore) {
  SUPRESS_UNUSED_WARNING();

  // change the working directory to the test directory
  chdir(TESTS_TEMP_DIR);

  // no package.json, so injection should not be ignored
  ASSERT_FALSE(nodejs_inject_ignore());

  // create package.json with dd-trace dependency
  char *package_json_path = malloc(strlen(TESTS_TEMP_DIR) + strlen("package.json") + 2);
  sprintf(package_json_path, "%s/package.json", TESTS_TEMP_DIR);

  FILE *package_json = fopen(package_json_path, "w");
  fprintf(package_json, "{\"dependencies\": {\"dd-trace\": \"^4.20.0\"}}");
  fclose(package_json);

  ASSERT_TRUE(nodejs_inject_ignore());

  int status = remove(package_json_path);
  ASSERT_EQ(status, 0);
  free(package_json_path);
}