// need to add copyright header!
#define _GNU_SOURCE

#include <assert.h>
#include <limits.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <dd/arena.h>
#include <dd/arena_str.h>
#include <dd/crashtracker.h>
#include <dd/injection_metadata_tracker.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/process.h>
#include <dd/strings.h>
#include <dd/telemetry.h>

#include "evals.h"
#include "python.h"

#define ENVS_ARENA_SIZE 65536  // 64KiB

#define ENV_PYTHONPATH "PYTHONPATH"
#define PYTHON_PKG_NAME "datadog-apm-library-python"

static version_tuple_t version = {.init = false};

/*
----------------------------------
1  |  1-8   PY_MAJOR_VERSION  0x03
----------------------------------
2  |  9-16  PY_MINOR_VERSION  0x04
----------------------------------
3  |  17-24 PY_MICRO_VERSION  0x01
----------------------------------
   |  25-28 PY_RELEASE_LEVEL  0xA
4  |
   |  29-32 PY_RELEASE_SERIAL 0x2
----------------------------------
Thus 3.4.1a2 is hexversion 0x030401a2 and 3.10.0 is hexversion 0x030a00f0.
*/
// Part of the Stable ABI since version 3.11.
EXTERN_WEAK const unsigned long Py_Version;
#define MAJOR_POS 3 * 8
#define MINOR_POS 2 * 8
#define PATCH_POS 1 * 8

#define PYTHON_MAX_VERSION_LENGTH 20

// Stable API
// "3.0a5+ (py3k:63103M, May 12 2008, 00:53:55) \n[GCC 4.2.3]"
EXTERN_WEAK const char *Py_GetVersion();

static void python_version_extract() {
  // we don't expect for the version to change during the injector lifetime
  version.init = true;

  if (&Py_Version) {
    // get semver and convert to string
    version.semver.major = (Py_Version >> MAJOR_POS) & 0xff;
    version.semver.minor = (Py_Version >> MINOR_POS) & 0xff;
    version.semver.patch = (Py_Version >> PATCH_POS) & 0xff;

    semver_to_string(version.string, VERSION_STRING_MAX, &version.semver);
  } else if (Py_GetVersion) {
    // get string and parse semver
    if (!strncpy_safer(version.string, Py_GetVersion(), VERSION_STRING_MAX)) {
      return;
    }
    semver_from_string(version.string, &version.semver);
  }
}

/**
 * @brief Try to exploit the linker\loader to find a symbol that is
 * 'unique[ish]' to python
 */
bool python_match(void) {
  DD_STAGE(PYTHON_MATCH);

  if (&Py_Version || Py_GetVersion) {
    python_version_extract();
    return true;
  }

  return false;
}

const version_tuple_t *python_get_version(void) {
  DD_STAGE(PYTHON_GET_VERSION_STRING);

  if (!version.init) {
    python_version_extract();
  }

  return &version;
}

bool python_inject_ignore(const semver_t *semver) {
  if (!semver) {
    DD_LOG_ERROR("Python version is not ready!");
    return false;
  }

  if (semver->major < 3 || (semver->major == 3 && semver->minor < 7)) {
    DD_LOG_INFO("Python 3.6 or older are not supported");
    set_injection_metadata_abort_incompatible_runtime("Python 3.6 or older are not supported");
    return true;
  }

  const args_t *args = process_get_args();
  if (!args) {
    DD_LOG_INFO("failed to get process arguments");
    set_injection_metadata_error_internal("failed to get process arguments");
    return true;
  }

  // check the command line for .py, see if it contains AnsiballZ
  for (int i = 0; i < args->argc; i++) {
    if (args->argv[i] && strstr(args->argv[i], ".py") && strstr(args->argv[i], "AnsiballZ")) {
      DD_LOG_INFO("Python process uses AnsiballZ");
      set_injection_metadata_abort_not_service("Not a service");
      return true;
    }
  }

  return false;
}

env_t *python_inject_envs(arena_t *arena, const char *package_path) {
  if (!arena || !package_path) {
    return NULL;
  }

  env_t *envs = NULL;
  if (!envs_merge(&envs, arena, ENV_PYTHONPATH, package_path, ":", ENV_APPEND, 0)) {
    DD_LOG_ERROR("failed to set PYTHONPATH");
    return NULL;
  }

  return envs;
}

void python_inject() {
  DD_STAGE(PYTHON_INJECT);

  uint8_t envs_buffer[ENVS_ARENA_SIZE] = {0};
  arena_t envs_arena = arena_new(envs_buffer, sizeof(envs_buffer));
  env_t *envs = NULL;

  // Python specific ignore rules
  if (python_inject_ignore(&version.semver)) {
    goto python_inject_end;  // Until we get rid of it, we must always call the go processor
  }

  char package_path_buf[PATH_MAX] = {0};
  char *package_path = language_package_path(
      package_path_buf, PYTHON_PKG_NAME, "version",
      (const char *[]){python_operations.codename, NULL}
  );
  if (package_path) {
    envs = python_inject_envs(&envs_arena, package_path);
    if (!envs) {
      DD_LOG_ERROR("failed to get Python environment variables");
      TELEMETRY_INCR("inject.anomaly", "reason:python_envs_error");
    }
  } else {
    DD_LOG_INFO("Python package path not found");
    set_injection_metadata_abort_not_installed();
  }

python_inject_end:
  envs_injector_inject(envs);
}

static const char *python_get_requirements_path(void) {
  char package_path_buf[PATH_MAX] = {0};
  char *package_path = language_package_path(
      package_path_buf, PYTHON_PKG_NAME, "version",
      (const char *[]){python_operations.codename, NULL}
  );
  return language_resolve_requirements_path(package_path, python_operations.codename);
}

language_operations const python_operations = {
    .codename = "python",
    .get_version = python_get_version,
    .is_match = python_match,
    .inject = python_inject,
    .update_workload_selection = python_populate_evaluators,
    .get_requirements_path = python_get_requirements_path,
};
