// need to add copyright header!
#define _GNU_SOURCE
#include <dd/arena_str.h>
#include <dd/log.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>

#include <dd/crashtracker.h>

#include "consts.h"
#include "nodejs.h"

#define NODE_MODULES_DD_TRACE "/node_modules/dd-trace"
#define NODE_INIT_JS "/node_modules/dd-trace/init.js"
#define NODE_INITIALIZE_MJS "/node_modules/dd-trace/initialize.mjs"
#define ENV_NODE_OPTIONS "NODE_OPTIONS"
#define ENVS_ARENA_SIZE 65536

typedef char node_api_basic_env[512];
node_api_basic_env env;

EXTERN_WEAK napi_status
napi_get_node_version(node_api_basic_env env, const napi_node_version **version);

static version_tuple_t version = {.init = false};

typedef struct {
  const char *key;
  const char *path;
} node_operations_support;

semver_t node_version16_0_0 = {16, 0, 0};
semver_t node_version20_6_0 = {20, 6, 0};

const node_operations_support fallback_node_options_support = {
    .key = "--require",
    .path = NODE_INIT_JS
};
const node_operations_support module_supported_with_import_node_support = {
    .key = "--import",
    .path = NODE_INITIALIZE_MJS
};
const node_operations_support module_supported_with_loader_node_support = {
    .key = "--loader",
    .path = NODE_INITIALIZE_MJS
};

static void nodejs_version_extract(void) {
  // we don't expect anything to change during the lifetime of the injector so we should try once.
  version.init = true;
  // parse version (semver and string)
  const napi_node_version *node_version;

  napi_status result = napi_get_node_version(env, &node_version);
  if (result != napi_ok) {
    return;
  }

  version.semver.major = node_version->major;
  version.semver.minor = node_version->minor;
  version.semver.patch = node_version->patch;

  semver_to_string(version.string, VERSION_STRING_MAX, &version.semver);
}

/**
 * @brief Try to exploit the linker\loader to find a symbol that is
 * 'unique[ish]' to nodejs
 * https://nodejs.org/api/n-api.html#napi_get_node_version
 * this will try to parse the version if nodejs was detected.
 * @return int true/false if the symbol was resolved by the linker/loader
 */
bool nodejs_match(void) {
  DD_STAGE(NODEJS_MATCH);

  // match node.js specific symbol
  if (napi_get_node_version == NULL) {
    return false;
  }

  nodejs_version_extract();
  return true;
}

/**
 * @brief Get the specific nodejs version
 * We are calling to `napi_get_node_version`, a function node exposes
 * https://nodejs.org/api/n-api.html#napi_get_node_version
 * @return int
 */
static const version_tuple_t *nodejs_get_version(void) {
  if (!version.init) {
    nodejs_version_extract();
  }
  return (const version_tuple_t *)&version;
}

// HELPER FUNCTIONS
// check if ESM mode is enabled
static bool use_esm(void) {
  char *esm = getenv("DD_NODEJS_EXPERIMENTAL_ESM");

  if (esm == NULL) {
    return false;
  }

  if (strcmp(esm, "1") == 0 || strcmp(esm, "true") == 0) {
    return true;
  }

  return false;
}

// check if the node.js version supports the --import or --loader option
static const node_operations_support *opts_support(void) {
  if (semver_compare(&version.semver, &node_version20_6_0) >= 0) {
    DD_LOG_DEBUG("using import node support");
    return &module_supported_with_import_node_support;
  }

  if (semver_compare(&version.semver, &node_version16_0_0) >= 0) {
    DD_LOG_DEBUG("using loader node support");
    return &module_supported_with_loader_node_support;
  }

  return NULL;
}

env_t *nodejs_inject_envs(arena_t *arena, const char *package_path) {
  if (!arena || !package_path) {
    return NULL;
  }

  const node_operations_support *support = NULL;
  const char *js_location;

  if (use_esm()) {
    support = opts_support();

    if (support != NULL) {
      js_location = arena_str_concat(arena, package_path, support->path, NULL);
      if (!js_location || access(js_location, R_OK) != 0) {
        DD_LOG_DEBUG(
            "file initialize.mjs does not exist in path %s, will fallback to --require", js_location
        );
        support = NULL;
      }
    }
  }

  // fallback to --require
  if (support == NULL) {
    support = &fallback_node_options_support;
    js_location = arena_str_concat(arena, package_path, support->path, NULL);
  }

  const char *injected_value = arena_str_concat(arena, support->key, " ", js_location, NULL);

  env_t *envs = NULL;
  if (!envs_merge(&envs, arena, ENV_NODE_OPTIONS, injected_value, " ", ENV_APPEND, 0)) {
    DD_LOG_ERROR("failed to set NODE_OPTIONS for Node.js");
    return NULL;
  }

  return envs;
}

/**
 * @brief Check if dd-trace is already installed by looking for node_modules/dd-trace folder.
 * Traverses up the directory tree from the current working directory.
 * @return true if dd-trace is already installed, false otherwise
 */
static bool nodejs_ddtrace_already_installed(void) {
  char cwd[PATH_MAX];
  if (getcwd(cwd, sizeof(cwd)) == NULL) {
    DD_LOG_DEBUG("failed to get current working directory, assuming injection should happen");
    return false;
  }

  char check_path[PATH_MAX];
  char *current_dir = cwd;

  // Traverse up the directory tree looking for node_modules/dd-trace
  while (current_dir != NULL && strlen(current_dir) > 1) {
    // Construct path to node_modules/dd-trace
    int written =
        snprintf(check_path, sizeof(check_path), "%s%s", current_dir, NODE_MODULES_DD_TRACE);
    if (written < 0 || (size_t)written >= sizeof(check_path)) {
      DD_LOG_DEBUG("path too long, skipping check for %s", current_dir);
      break;
    }

    // Check if the directory exists
    struct stat st;
    if (stat(check_path, &st) == 0 && S_ISDIR(st.st_mode)) {
      DD_LOG_INFO("dd-trace already installed at %s, skipping injection", check_path);
      return true;
    }

    DD_LOG_DEBUG("dd-trace not found at %s", check_path);

    // Move to parent directory
    char *last_slash = strrchr(current_dir, '/');
    if (last_slash == NULL || last_slash == current_dir) {
      break;
    }
    *last_slash = '\0';
  }

  return false;
}

static void nodejs_inject(void) {
  uint8_t envs_buffer[ENVS_ARENA_SIZE] = {0};
  arena_t envs_arena = arena_new(envs_buffer, sizeof(envs_buffer));
  env_t *envs = NULL;

  // Check if dd-trace is already installed
  if (nodejs_ddtrace_already_installed()) {
    goto nodejs_inject_end;
  }

  char package_path_buf[PATH_MAX] = {0};
  char *package_path = language_package_path(
      package_path_buf, "datadog-apm-library-js", "version", (const char *[]){"js", NULL}
  );

  if (!package_path) {
    DD_LOG_INFO("node.js package path not found");
    goto nodejs_inject_end;
  }

  envs = nodejs_inject_envs(&envs_arena, package_path);

nodejs_inject_end:
  envs_injector_inject(envs);
}

language_operations const nodejs_operations = {
    .codename = "nodejs",
    .get_version = nodejs_get_version,
    .is_match = nodejs_match,
    .inject = nodejs_inject,
};
