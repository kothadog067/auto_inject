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
  char *node_modules_path = malloc(strlen(TESTS_TEMP_DIR) + strlen("node_modules") + 2);
  sprintf(node_modules_path, "%s/node_modules", TESTS_TEMP_DIR);

  char *dd_trace_path = malloc(strlen(TESTS_TEMP_DIR) + strlen("node_modules/dd-trace") + 2);
  sprintf(dd_trace_path, "%s/node_modules/dd-trace", TESTS_TEMP_DIR);

  // create node_modules directory (ignore EEXIST error)
  int result1 = mkdir(node_modules_path, 0700);

  if (result1 != 0 && errno != EEXIST) {
    DD_LOG_ERROR("failed to create node_modules directory: %s", node_modules_path);
  }

  // create dd-trace directory (ignore EEXIST error)
  int result2 = mkdir(dd_trace_path, 0700);
  if (result2 != 0 && errno != EEXIST) {
    // Log error but don't fail setup - let individual tests handle it
    DD_LOG_ERROR("failed to create dd-trace directory: %s", dd_trace_path);
  }

  // create test files that Node.js injection might need
  char *init_js_path = malloc(strlen(TESTS_TEMP_DIR) + strlen("node_modules/dd-trace/init.js") + 2);
  sprintf(init_js_path, "%s/node_modules/dd-trace/init.js", TESTS_TEMP_DIR);

  char *initialize_mjs_path =
      malloc(strlen(TESTS_TEMP_DIR) + strlen("node_modules/dd-trace/initialize.mjs") + 2);
  sprintf(initialize_mjs_path, "%s/node_modules/dd-trace/initialize.mjs", TESTS_TEMP_DIR);

  // create init.js file (for --require)
  FILE *init_js = fopen(init_js_path, "w");
  if (init_js) {
    fprintf(init_js, "// Test init.js file for Node.js injection\n");
    fclose(init_js);
  }

  // create initialize.mjs file (for --import/--loader)
  FILE *initialize_mjs = fopen(initialize_mjs_path, "w");
  if (initialize_mjs) {
    fprintf(initialize_mjs, "// Test initialize.mjs file for Node.js ESM injection\n");
    fclose(initialize_mjs);
  }

  // free allocated memory
  free(node_modules_path);
  free(dd_trace_path);
  free(init_js_path);
  free(initialize_mjs_path);
}

UTEST_F_TEARDOWN(lang_nodejs) {
  SUPRESS_UNUSED_WARNING();
}

UTEST_F(lang_nodejs, inject_envs_import) {
  SUPRESS_UNUSED_WARNING();

  // Set specific Node.js version for this test
  mock_node_version.major = 20;
  mock_node_version.minor = 6;
  mock_node_version.patch = 0;
  mock_node_version.release = 0;

  setenv("DD_NODEJS_EXPERIMENTAL_ESM", "1", 1);  // Force ESM mode

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  env_t *envs = nodejs_inject_envs(&arena, TESTS_TEMP_DIR);

  ASSERT_EQ(envs_count(envs), (size_t)1);

  char *expected_node_options = malloc(
      strlen("--import ") + strlen(TESTS_TEMP_DIR) +
      strlen("node_modules/dd-trace/initialize.mjs") + 2
  );
  sprintf(
      expected_node_options, "--import %s/node_modules/dd-trace/initialize.mjs", TESTS_TEMP_DIR
  );

  struct {
    const char *name;
    const char *value;
  } envs_expected = {"NODE_OPTIONS", expected_node_options};

  EXPECT_STREQ(envs_expected.name, envs->name);
  EXPECT_STREQ(envs_expected.value, envs->value);

  free(expected_node_options);
}

UTEST_F(lang_nodejs, inject_envs_loader) {
  SUPRESS_UNUSED_WARNING();

  mock_node_version.major = 16;
  mock_node_version.minor = 0;
  mock_node_version.patch = 0;
  mock_node_version.release = 0;

  setenv("DD_NODEJS_EXPERIMENTAL_ESM", "1", 1);  // Force ESM mode

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  env_t *envs = nodejs_inject_envs(&arena, TESTS_TEMP_DIR);

  ASSERT_EQ(envs_count(envs), (size_t)1);

  char *expected_node_options = malloc(
      strlen("--loader ") + strlen(TESTS_TEMP_DIR) +
      strlen("node_modules/dd-trace/initialize.mjs") + 2
  );
  sprintf(
      expected_node_options, "--loader %s/node_modules/dd-trace/initialize.mjs", TESTS_TEMP_DIR
  );

  struct {
    const char *name;
    const char *value;
  } envs_expected = {"NODE_OPTIONS", expected_node_options};

  EXPECT_STREQ(envs_expected.name, envs->name);
  EXPECT_STREQ(envs_expected.value, envs->value);

  free(expected_node_options);
}

UTEST_F(lang_nodejs, inject_envs_require) {
  SUPRESS_UNUSED_WARNING();

  mock_node_version.major = 16;
  mock_node_version.minor = 0;
  mock_node_version.patch = 0;
  mock_node_version.release = 0;

  setenv("DD_NODEJS_EXPERIMENTAL_ESM", "0", 1);  // Disable ESM mode (use --require)

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  env_t *envs = nodejs_inject_envs(&arena, TESTS_TEMP_DIR);

  ASSERT_EQ(envs_count(envs), (size_t)1);

  char *expected_node_options = malloc(
      strlen("--require ") + strlen(TESTS_TEMP_DIR) + strlen("node_modules/dd-trace/init.js") + 2
  );
  sprintf(expected_node_options, "--require %s/node_modules/dd-trace/init.js", TESTS_TEMP_DIR);

  struct {
    const char *name;
    const char *value;
  } envs_expected = {"NODE_OPTIONS", expected_node_options};

  EXPECT_STREQ(envs_expected.name, envs->name);
  EXPECT_STREQ(envs_expected.value, envs->value);

  free(expected_node_options);
}