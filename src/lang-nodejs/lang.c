// need to add copyright header!
#include <stdlib.h>

#include "../errors.h"
#include "consts.h"
#include <dd/environ.h>
#include <dd/lang/languages.h>
#include <dd/string_macros.h>

typedef char node_api_basic_env[512];
node_api_basic_env env;

extern napi_status __attribute__((weak))
napi_get_node_version(node_api_basic_env env,
                      const napi_node_version **version);

napi_status (*napi_get_node_version_ptr)(node_api_basic_env,
                                         const napi_node_version **);
/**
 * @brief Try to exploit the linker\loader to find a symbol that is
 * 'unique[ish]' to nodejs
 * https://nodejs.org/api/n-api.html#napi_get_node_version
 * @return int true/false if the symbol was resolved by the linker/loader
 */
error_codes nodejs_match() {
  napi_get_node_version_ptr = napi_get_node_version;
  return napi_get_node_version_ptr ? MATCH_SUCCESS : MATCH_ERROR;
}

/**
 * @brief Get the specific nodejs version
 * We are calling to `napi_get_node_version`, a function node exposes
 * https://nodejs.org/api/n-api.html#napi_get_node_version
 * @param node_version_out
 * @return int
 */
error_codes nodejs_get_version(semver_t *node_version_out) {
  const napi_node_version *node_version;
  if (!napi_get_node_version_ptr) {
    return NODEJS_NO_VERSION_FUNCTION;
  }

  napi_status result = napi_get_node_version(env, &node_version);
  if (result != napi_ok) {
    return NODEJS_VERSION_FAIL;
  }

  node_version_out->major = node_version->major;
  node_version_out->minor = node_version->minor;
  node_version_out->patch = node_version->patch;
  return NODEJS_OK;
}

error_codes update_node_options(const char *additional_node_options) {
  return merge_environ(NODE_OPTIONS, additional_node_options,
                       getenv(NODE_OPTIONS));
}

#include <stdio.h>
#define PARAMS(a) (EXPERIMENTIZE(a), STABLIZE(a))

#define TRY_EXPERIMENT_OR_STABLE(method, experiment, stable)                   \
  do {                                                                         \
    if (file_exists(experiment) == SUCCESS) {                                  \
      return update_node_options(CONCAT_WITH_SPACE(method, experiment));       \
    }                                                                          \
    if (file_exists(stable) == ERROR_FILE_DOESNT_EXISTS) {                     \
      return ERROR_FILE_DOESNT_EXISTS;                                         \
    }                                                                          \
    return update_node_options(CONCAT_WITH_SPACE(method, stable));             \
  } while (0)

error_codes update_environment_variables(const semver_t *nodejs_version) {
  // according to INPLAT-136
  // v < 16.0.0
  if (compare_semver_Mmp(nodejs_version, 16, 0, 0) == -1) {
    TRY_EXPERIMENT_OR_STABLE(NODEJS_REQUIRE,
                             EXPERIMENTIZE(NODEJS_DEFAULT_INITJS_PATH),
                             STABLIZE(NODEJS_DEFAULT_INITJS_PATH));
    // 16.0.0 <= v < 20.6.0
  } else if (compare_semver_Mmp(nodejs_version, 20, 6, 0) == -1) {
    TRY_EXPERIMENT_OR_STABLE(NODEJS_LOADER,
                             EXPERIMENTIZE(NODEJS_DEFAULT_INITIALIZEMJS_PATH),
                             STABLIZE(NODEJS_DEFAULT_INITIALIZEMJS_PATH));
  } else {
    // v >= 20.6.0
    TRY_EXPERIMENT_OR_STABLE(NODEJS_IMPORT,
                             EXPERIMENTIZE(NODEJS_DEFAULT_INITIALIZEMJS_PATH),
                             STABLIZE(NODEJS_DEFAULT_INITIALIZEMJS_PATH));
  }
}

/**
 * @brief Modify the environment variables\cmdline arguments as needed to
 * support injection of nodejs libraries
 *
 * @return int
 */
error_codes nodejs_inject(void) {
  semver_t nodejs_version;
  error_codes error = nodejs_get_version(&nodejs_version);
  if (error != NODEJS_OK) {
    return error;
  }

  return update_environment_variables(&nodejs_version);
}

const language_operations node_operations = {.get_version = nodejs_get_version,
                                             .is_match = nodejs_match,
                                             .inject = nodejs_inject,
                                             .name =
                                                 "nodeJS language detector"};
