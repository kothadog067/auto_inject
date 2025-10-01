// need to add copyright header!
#define _GNU_SOURCE
#include <dd/arena_str.h>
#include <dd/log.h>
#include <limits.h>
#include <string.h>
#include <unistd.h>

#include "consts.h"
#include "nodejs.h"

#define NODE_INIT_JS "/node_modules/dd-trace/init.js"
#define NODE_INITIALIZE_MJS "/node_modules/dd-trace/initialize.mjs"
#define ENV_NODE_OPTIONS "NODE_OPTIONS"
#define ENVS_ARENA_SIZE 65536

typedef char node_api_basic_env[512];
node_api_basic_env env;

EXTERN_WEAK napi_status
napi_get_node_version(node_api_basic_env env, const napi_node_version **version);

typedef struct {
  const char *key;
  const char *path;
} node_operations_support;

semver_t node_version16_0_0 = {16, 0, 0, NULL, NULL};
semver_t node_version20_6_0 = {20, 6, 0, NULL, NULL};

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

// HELPER FUNCTIONS
// check if ESM mode is enabled
bool use_esm(void) {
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
const node_operations_support *opts_support(void) {
  semver_t lang_version;
  if (nodejs_get_version(&lang_version)) {
    if (semver_compare(&lang_version, &node_version20_6_0) >= 0) {
      DD_LOG_DEBUG("using import node support");
      return &module_supported_with_import_node_support;
    }

    if (semver_compare(&lang_version, &node_version16_0_0) >= 0) {
      DD_LOG_DEBUG("using loader node support");
      return &module_supported_with_loader_node_support;
    }
  }

  return NULL;
}

bool nodejs_inject_ignore() {
  char cwd[PATH_MAX];

  if (getcwd(cwd, sizeof(cwd)) == NULL) {
    DD_LOG_DEBUG("failed to get current working directory, assuming injection should happen");
    return false;
  }

  for (;;) {
    if (strcmp(cwd, "/") == 0) {
      DD_LOG_DEBUG("checked root directory; no package.json with dd-trace found");
      return false;
    }

    char candidate[PATH_MAX] = {0};
    int n = snprintf(candidate, sizeof(candidate), "%s/package.json", cwd);

    if (n >= 0 && n < (int)sizeof(candidate)) {
      if (access(candidate, F_OK) == 0) {
        DD_LOG_DEBUG("found package.json at %s", candidate);
  
        // Found package.json, now check for dd-trace
        FILE *f = fopen(candidate, "r");
        if (f == NULL) {
          DD_LOG_DEBUG("error opening package.json at %s", candidate);
          return false;
        }
        
        char buffer[4096];
        while (fgets(buffer, sizeof(buffer), f) != NULL) {
          if (strstr(buffer, "\"dd-trace\"") != NULL) {
            fclose(f);
            DD_LOG_DEBUG("found dd-trace dependency in %s, skipping injection", candidate);
            return true;
          }
        }
      
        fclose(f);
      }
    }

    char *slash = strrchr(cwd, '/');
    if (slash == cwd) {
      cwd[1] = '\0'; // parent of "/x" is "/"
    } else {
      *slash = '\0'; // parent of "/x/y" is "/x"
    }    
  }

  return false;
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

      if (!js_location || access(js_location, F_OK) != 0) {
        DD_LOG_DEBUG(
            "file initialize.mjs does not exist in path %s, will fallback to --require", js_location
        );
        support = NULL;
      }
    }
  }

  // fallback to --require
  if (support == NULL) {
    DD_LOG_DEBUG("support is NULL, falling back to --require");
    support = &fallback_node_options_support;
    js_location = arena_str_concat(arena, package_path, support->path, NULL);
  }

  const char *prev_env_value = getenv(ENV_NODE_OPTIONS);
  const char *new_env_value;
  if (prev_env_value && strlen(prev_env_value) > 0) {
    new_env_value =
        arena_str_concat(arena, prev_env_value, " ", support->key, " ", js_location, NULL);
  } else {
    new_env_value = arena_str_concat(arena, support->key, " ", js_location, NULL);
  }

  // add an environment variable to the list envs
  env_t *envs = NULL;
  if (!envs_add(&envs, arena, ENV_NODE_OPTIONS, new_env_value)) {
    DD_LOG_ERROR("failed to set NODE_OPTIONS for Node.js");
    return NULL;
  }

  return envs;
}

void nodejs_inject(void) {
  uint8_t envs_buffer[ENVS_ARENA_SIZE] = {0};
  arena_t envs_arena = arena_new(envs_buffer, sizeof(envs_buffer));
  env_t *envs = NULL;

  char package_path_buf[PATH_MAX] = {0};
  char *package_path = language_package_path(
      package_path_buf, "datadog-apm-library-js", "version", (const char *[]){"js", NULL}
  );

  if (!package_path) {
    DD_LOG_INFO("node.js package path not found");
    goto nodejs_inject_end;
  }

  if (nodejs_inject_ignore()) {
    DD_LOG_INFO("node.js injection ignored due to existing dd-trace dependency");
    goto nodejs_inject_end;
  }

  envs = nodejs_inject_envs(&envs_arena, package_path);

nodejs_inject_end:
  envs_injector_inject(envs);
}

language_operations const nodejs_operations = {
    .codename = "nodejs",
    .get_version_semver = nodejs_get_version,
    .get_version_string = nodejs_get_version_string,
    .is_match = nodejs_match,
    .inject = nodejs_inject,
};
