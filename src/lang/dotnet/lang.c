// need to add copyright header!
#define _GNU_SOURCE
#include <link.h>
#include <string.h>

#include <dd/arena_str.h>
#include <dd/crashtracker.h>
#include <dd/injection_metadata_tracker.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/process.h>
#include <dd/strings.h>
#include <dd/telemetry.h>
#include <dd/version.h>

#include "consts.h"
#include "dotnet.h"

#define ENVS_ARENA_SIZE 65536  // 64KiB
#define DOTNET_PKG_NAME "datadog-apm-library-dotnet"
#define DOTNET_SO "Datadog.Trace.ClrProfiler.Native.so"
#define DATADOG_DOTNET_INSTRUMENTED "Datadog.Trace.ClrProfiler.Native"

extern char **environ;

typedef struct dotnet_signature {
  char signature[sizeof(bundleHeaderPlaceholder)];
  char padding[8];
  char *version;
} dotnet_signature_t;

dotnet_signature_t *dotnet_signature;
static version_tuple_t version = {.init = false};

typedef struct {
  const char *lib_version;
  const char *installation_location;
  platform_os_type os;
  const char *os_str;
  platform_libc_flavor libc;
  platform_architecture_type arch;
  const char *arch_str;
} dotnet_core_environment_info;

bool check_for_datadog_dotnet_instrumented(const char *arg) {
  FILE *file = fopen(arg, "r");
  if (file == NULL) {
    return false;
  }

  char buffer[4096];
  while (fgets(buffer, sizeof(buffer), file) != NULL) {
    if (strstr(buffer, DATADOG_DOTNET_INSTRUMENTED) != NULL) {
      fclose(file);
      return true;
    }
  }

  fclose(file);
  return false;
}

bool dotnet_inject_ignore() {
  const args_t *args = process_get_args();
  if (!args) {
    DD_LOG_INFO("failed to get process arguments");
    set_injection_metadata_error_internal("failed to get process arguments");
    return true;
  }

  // TODO: need to fix this INPLAT-992 (https://datadoghq.atlassian.net/browse/INPLAT-992)
  if (args->argc == 1 && strcmp(args->argv[0], "dotnet") == 0) {
    set_injection_metadata_abort_builtin();
    return true;
  }

  // don't instrument if the tracer is already installed
  int found_flags = 0;

  char **envs = environ;
  for (int i = 0; envs[i] != NULL; i++) {
    char *env_str = envs[i];

    if (strncmp(env_str, "CORECLR_PROFILER_PATH", sizeof("CORECLR_PROFILER_PATH") - 1) == 0) {
      found_flags |= 1;
    }

    if (strcmp(env_str, "CORECLR_ENABLE_PROFILING=1") == 0) {
      found_flags |= 2;
    }
  }

  if (found_flags == 3) {
    set_injection_metadata_abort_already_instrumented();
    return true;
  }

  const char *ignore_args[] = {
      "build",
      "clean",
      "restore",
      "publish",
  };

  if (args->argc > 1) {
    for (size_t i = 0; i < ARRAY_LENGTH(ignore_args); i++) {
      if (strcmp(args->argv[1], ignore_args[i]) == 0) {
        set_injection_metadata_abort_not_service("Not a service");
        return true;
      }
    }

    for (int i = 1; i < args->argc; i++) {
      // check if the argument is a .dll file
      if (strlen(args->argv[i]) < 4 ||
          strcmp(args->argv[i] + strlen(args->argv[i]) - 4, ".dll") != 0) {
        continue;
      }

      // check if the .dll file contains the Datadog.Trace.ClrProfiler.Native string
      if (check_for_datadog_dotnet_instrumented(args->argv[i])) {
        set_injection_metadata_abort_already_instrumented();
        return true;
      }
    }
  }

  if (args->argc >= 1) {
    if (check_for_datadog_dotnet_instrumented(args->argv[0])) {
      set_injection_metadata_abort_already_instrumented();
      return true;
    }

    char dll_path[PATH_MAX];
    snprintf(dll_path, sizeof(dll_path), "%s.dll", args->argv[0]);
    if (check_for_datadog_dotnet_instrumented(dll_path)) {
      set_injection_metadata_abort_already_instrumented();
      return true;
    }
  }

  return false;
}

bool dotnet_core_is_supported_environment(dotnet_core_environment_info *env) {
  if (env->os != PLATFORM_LINUX) {
    DD_LOG_ERROR("unsupported .NET platform for %s", env->os_str);
    return false;
  }

  if (env->libc == LIBC_MUSL) {
    if (env->arch == ARCH_X86_64) {
      return true;
    }

    if (env->arch == ARCH_AARCH64) {
      semver_t semver = {0};
      if (env->lib_version[0] == '\0') {
        return true;
      } else if (semver_from_string(env->lib_version, &semver) == 1 &&
                 semver_compare(&semver, &(semver_t){3, 2, 0}) >= 0) {
        return true;
      }
    }
  } else if (env->arch == ARCH_X86_64 || env->arch == ARCH_AARCH64) {
    return true;
  }

  DD_LOG_ERROR("unsupported .NET architecture for %s", env->arch_str);
  return false;
}

const char *dotnet_core_CLR_profiler_path(arena_t *arena, dotnet_core_environment_info *env) {
  if (!dotnet_core_is_supported_environment(env)) {
    return NULL;
  }

  char clr_profiler_path_buf[PATH_MAX];
  semver_t semver = {0};

  // .NET added support for both C-runtimes in 2.56.0, but requires pointing
  // to arch-specific folders, to make sure we use the right libc version.
  // In 3.0.0 we use universal binaries, so point to the root folder instead
  bool user_arch_specific_folder = false;
  if (env->lib_version[0] != '\0') {
    if (!semver_from_string(env->lib_version, &semver)) {
      DD_LOG_ERROR("invalid .NET version: %s", env->lib_version);
      return NULL;
    } else if (semver_compare(&semver, &(semver_t){2, 56, 0}) >= 0 &&
               semver_compare(&semver, &(semver_t){3, 0, 0}) < 0) {
      user_arch_specific_folder = true;
    }
  }

  if (user_arch_specific_folder) {
    const char *sub_dir = NULL;
    if (env->os == PLATFORM_LINUX) {
      sub_dir = "linux";
    }

    char buffer[PATH_MAX];

    if (env->libc == LIBC_MUSL) {
      sub_dir = arena_str_concat(arena, sub_dir, "-musl", NULL);
      if (!sub_dir) {
        DD_LOG_ERROR("failed to format arch subdirectory path");
        return NULL;
      }
    }

    if (!snprintf_safer(buffer, sizeof(buffer), "%s-%s", sub_dir, env->arch_str)) {
      DD_LOG_ERROR("failed to format arch subdirectory path: buffer too small");
      return NULL;
    }
    sub_dir = buffer;

    if (!snprintf_safer(
            clr_profiler_path_buf, sizeof(clr_profiler_path_buf), "%s/%s/%s",
            env->installation_location, sub_dir, DOTNET_SO
        )) {
      DD_LOG_ERROR("failed to format clr profiler path with subdirectory: buffer too small");
      return NULL;
    }
  } else if (!snprintf_safer(
                 clr_profiler_path_buf, sizeof(clr_profiler_path_buf), "%s/%s",
                 env->installation_location, DOTNET_SO
             )) {
    DD_LOG_ERROR("failed to format clr profiler path: buffer too small");
    return NULL;
  }

  const char *clr_profiler_path = arena_str_dup(arena, clr_profiler_path_buf);
  return clr_profiler_path;
}

const char *dotnet_core_ld_preload_path(arena_t *arena, dotnet_core_environment_info *env) {
  if (!dotnet_core_is_supported_environment(env)) {
    return NULL;
  }

  semver_t semver = {0};
  char ld_preload_path_buf[PATH_MAX];

  if (env->lib_version[0] == '\0') {
    return NULL;
  } else if (!semver_from_string(env->lib_version, &semver)) {
    DD_LOG_ERROR("invalid .NET version: %s", env->lib_version);
    return NULL;
  } else if (semver_compare(&semver, &(semver_t){3, 0, 0}) < 0) {
    return NULL;
  }

  if (!snprintf_safer(
          ld_preload_path_buf, sizeof(ld_preload_path_buf),
          "%s/continuousprofiler/Datadog.Linux.ApiWrapper.x64.so", env->installation_location
      )) {
    DD_LOG_ERROR("failed to format ld preload path");
    return NULL;
  }
  const char *ld_preload_path = arena_str_dup(arena, ld_preload_path_buf);
  return ld_preload_path;
}

static bool find_signature_in_buffer(void *buffer, size_t buffer_len) {
  dotnet_signature =
      memmem(buffer, buffer_len, &bundleHeaderPlaceholder, sizeof(bundleHeaderPlaceholder));

  if (dotnet_signature == NULL) {
    dotnet_signature = memmem(buffer, buffer_len, &testVarPlaceholder, sizeof(testVarPlaceholder));
  }
  return dotnet_signature != NULL;
}

static int sections_cb(struct dl_phdr_info *info, __attribute__((unused)) size_t size, void *data) {
  bool *res = (bool *)data;
  for (size_t i = 0; i < info->dlpi_phnum; i++) {
    // find the a data section (Writable, Readable, NOT eXectuable, and PT_LOAD)
    if (((uintmax_t)info->dlpi_phdr[i].p_flags & (PF_R | PF_W)) != (PF_R | PF_W)) {
      continue;
    }

    if (info->dlpi_phdr[i].p_type != PT_LOAD) {
      continue;
    }

    // we do p_filesz to make sure we dont waste time on parsing bss
    *res = find_signature_in_buffer(
        (void *)(info->dlpi_addr + info->dlpi_phdr[i].p_vaddr), info->dlpi_phdr[i].p_filesz
    );
    if (*res) {
      return 1;
    }
  }
  return 1;
}

static bool find_signature_in_data_sections() {
  bool res = false;
  dl_iterate_phdr(sections_cb, &res);
  // we don't expect (for now) for anything to change during the injectors lifetime
  version.init = true;
  return res;
}

/**
 * @brief Try to exploit the linker\loader to find a symbol that is
 * 'unique[ish]' to dotnet
 */
bool dotnet_match(void) {
  DD_STAGE(DOTNET_MATCH);

  return find_signature_in_data_sections();
}

void dotnet_version_extraction() {
  if (!dotnet_signature->version) {
    DD_LOG_DEBUG("could not find version string!");
    return;
  }
  semver_from_string(dotnet_signature->version, &version.semver);
  strncpy_safer(version.string, dotnet_signature->version, VERSION_STRING_MAX);
}

const version_tuple_t *dotnet_get_version(void) {
  if (!version.init) {
    dotnet_version_extraction();
  }
  return (const version_tuple_t *)&version;
}

env_t *dotnet_inject_envs(arena_t *arena, const char *package_path) {
  if (!arena || !package_path) {
    return NULL;
  }

  platform_architecture_type arch = platform_architecture();
  const char *arch_str = platform_architecture_str();

  if (arch == ARCH_X86_64) {
    arch_str = "x64";
  } else if (arch == ARCH_AARCH64) {
    arch_str = "arm64";
  } else {
    DD_LOG_ERROR("unsupported architecture: %s", arch_str);
    return NULL;
  }

  dotnet_core_environment_info env = {
      .lib_version = language_sdk_version(),
      .installation_location = package_path,
      .os = platform_kernel(),
      .os_str = platform_kernel_name(),
      .libc = platform_libc(),
      .arch = arch,
      .arch_str = arch_str,
  };

  const char *clr_profiler_path = dotnet_core_CLR_profiler_path(arena, &env);
  if (!clr_profiler_path) {
    DD_LOG_ERROR("failed to get CLR profiler path");
    return NULL;
  }

  const char *ld_preload_path = dotnet_core_ld_preload_path(arena, &env);

  env_t *envs = NULL;
  if (!envs_add(&envs, arena, "DD_DOTNET_TRACER_HOME", package_path) ||
      !envs_add(&envs, arena, "CORECLR_ENABLE_PROFILING", "1") ||
      !envs_add(&envs, arena, "CORECLR_PROFILER", "{846F5F1C-F9AE-4B07-969E-05C26BC060D8}") ||
      !envs_add(&envs, arena, "CORECLR_PROFILER_PATH", clr_profiler_path)) {
    DD_LOG_ERROR("failed to add environment variables");
    return NULL;
  }

  if (!ld_preload_path) {
    DD_LOG_INFO("LD_PRELOAD not supported for this environment");
    return envs;
  }

  if (!envs_merge(&envs, arena, "LD_PRELOAD", ld_preload_path, " ", ENV_PREPEND, 1024)) {
    DD_LOG_ERROR("env LD_PRELOAD exceeds the maximum allowed length of 1024 bytes");
    return NULL;
  }

  return envs;
}

void dotnet_inject(void) {
  DD_STAGE(DOTNET_INJECT);
  uint8_t envs_buffer[ENVS_ARENA_SIZE] = {0};
  arena_t envs_arena = arena_new(envs_buffer, sizeof(envs_buffer));
  env_t *envs = NULL;

  char package_path_buf[PATH_MAX] = {0};
  char *package_path = language_package_path(
      package_path_buf, DOTNET_PKG_NAME, DOTNET_SO,
      (const char *[]){dotnet_operations.codename, NULL}
  );

  if (!package_path) {
    DD_LOG_INFO("dotnet package path not found");
    set_injection_metadata_abort_not_installed();
    goto dotnet_inject_end;
  }

  if (dotnet_inject_ignore()) {
    DD_LOG_INFO("dotnet injection ignored");
    goto dotnet_inject_end;
  }

  envs = dotnet_inject_envs(&envs_arena, package_path);
  if (!envs) {
    DD_LOG_ERROR("failed to get dotnet environment variables");
    TELEMETRY_INCR("inject.anomaly", "reason:dotnet_envs_error");
  }

dotnet_inject_end:
  envs_injector_inject(envs);
}

static const char *dotnet_get_requirements_path(void) {
  char package_path_buf[PATH_MAX] = {0};
  char *package_path = language_package_path(
      package_path_buf, DOTNET_PKG_NAME, DOTNET_SO,
      (const char *[]){dotnet_operations.codename, NULL}
  );
  return language_resolve_requirements_path(package_path, dotnet_operations.codename);
}

language_operations const dotnet_operations = {
    .codename = "dotnet",
    .get_version = dotnet_get_version,
    .is_match = dotnet_match,
    .inject = dotnet_inject,
    .get_requirements_path = dotnet_get_requirements_path,
};
