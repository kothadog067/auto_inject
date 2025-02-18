// need to add copyright header!
#include <assert.h>
#include <stdio.h>
#include <stdlib.h>

#include "consts.h"
#include "nodejs.h"

typedef char node_api_basic_env[512];
node_api_basic_env env;

EXTERN_WEAK napi_status
napi_get_node_version(node_api_basic_env env, const napi_node_version **version);

/**
 * @brief Try to exploit the linker\loader to find a symbol that is
 * 'unique[ish]' to nodejs
 * https://nodejs.org/api/n-api.html#napi_get_node_version
 * @return int true/false if the symbol was resolved by the linker/loader
 */
int nodejs_match(void) {
  return napi_get_node_version ? 1 : 0;
}

/**
 * @brief Get the specific nodejs version
 * We are calling to `napi_get_node_version`, a function node exposes
 * https://nodejs.org/api/n-api.html#napi_get_node_version
 * @param node_version_out
 * @return int
 */
int nodejs_get_version(semver_t *node_version_out) {
  const napi_node_version *node_version;
  if (!nodejs_match()) {
    return 0;
  }

  napi_status result = napi_get_node_version(env, &node_version);
  if (result != napi_ok) {
    return 0;
  }

  node_version_out->major = node_version->major;
  node_version_out->minor = node_version->minor;
  node_version_out->patch = node_version->patch;
  return 1;
}

int nodejs_get_version_string(char *out, size_t out_max_len) {
  semver_t node_version;

  if (out_max_len < 1 || !out || !nodejs_get_version(&node_version)) {
    return 0;
  }

  return semver_to_string(out, out_max_len, &node_version);
}

int nodejs_entry_point_path_exists(void) {
  return (directory_exists(PREFIX_OCI_PKG_PATH) &&
          any_files_exist(nodejs_entry_point_oci_path, nodejs_entry_point_oci_path_count)) ||
         (directory_exists(PREFIX_OLD_PKG_PATH) &&
          any_files_exist(nodejs_entry_point_old_path, nodejs_entry_point_old_path_count));
}

language_operations const nodejs_operations = {
    .codename = "nodejs",
    .entry_point_path_exists = nodejs_entry_point_path_exists,
    .get_version_semver = nodejs_get_version,
    .get_version_string = nodejs_get_version_string,
    .is_match = nodejs_match
};
