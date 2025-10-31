// need to add copyright header!
#define _GNU_SOURCE
#include <link.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <dd/arena_str.h>
#include <dd/crashtracker.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/process.h>
#include <dd/strings.h>
#include <dd/telemetry.h>

#include "consts.h"
#include "dotnet.h"

#define DL_ITERATE_PHDR_STOP 1
#define DL_ITERATE_PHDR_CONTINUE 0

#define ENVS_ARENA_SIZE 65536  // 64KiB
#define DOTNET_SO "Datadog.Trace.ClrProfiler.Native.so"
#define DATADOG_DOTNET_INSTRUMENTED "Datadog.Trace.ClrProfiler.Native"

extern char **environ;

typedef struct dotnet_signature {
  char signature[sizeof(bundleHeaderPlaceholder)];
  char padding[8];
  char *version;
} dotnet_signature_t;

dotnet_signature_t *dotnet_signature;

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
  args_t *args = process_get_args();
  if (!args) {
    DD_LOG_INFO("failed to get process arguments");
    return true;
  }

  if (args->argc == 1 && strcmp(args->argv[0], "dotnet") == 0) {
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
        return true;
      }
    }
  }

  if (args->argc >= 1) {
    if (check_for_datadog_dotnet_instrumented(args->argv[0])) {
      return true;
    }

    char dll_path[PATH_MAX];
    snprintf(dll_path, sizeof(dll_path), "%s.dll", args->argv[0]);
    if (check_for_datadog_dotnet_instrumented(dll_path)) {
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
                 semver_compare(&semver, &(semver_t){3, 2, 0, NULL, NULL}) >= 0) {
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
    } else if (semver_compare(&semver, &(semver_t){2, 56, 0, NULL, NULL}) >= 0 &&
               semver_compare(&semver, &(semver_t){3, 0, 0, NULL, NULL}) < 0) {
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
  } else if (semver_compare(&semver, &(semver_t){3, 0, 0, NULL, NULL}) < 0) {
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

static int find_signature_in_buffer(void *buffer, size_t buffer_len) {
  dotnet_signature =
      memmem(buffer, buffer_len, &bundleHeaderPlaceholder, sizeof(bundleHeaderPlaceholder));

  if (dotnet_signature == NULL) {
    dotnet_signature = memmem(buffer, buffer_len, &testVarPlaceholder, sizeof(testVarPlaceholder));
  }
  return dotnet_signature == NULL ? 0 : 1;
}

int sections_cb(
    struct dl_phdr_info *info,
    __attribute__((unused)) size_t size,
    __attribute__((unused)) void *data
) {
  for (size_t i = 0; i < info->dlpi_phnum; i++) {
    // find the a data section (Writable, Readable, NOT eXectuable, and PT_LOAD)
    if (((uintmax_t)info->dlpi_phdr[i].p_flags & (PF_R | PF_W)) != (PF_R | PF_W)) {
      continue;
    }

    if (info->dlpi_phdr[i].p_type != PT_LOAD) {
      continue;
    }

    // we do p_filesz to make sure we dont waste time on parsing bss
    *((int *)data) = find_signature_in_buffer(
        (void *)(info->dlpi_addr + info->dlpi_phdr[i].p_vaddr), info->dlpi_phdr[i].p_filesz
    );
    if (*((int *)data) == 1) {
      return DL_ITERATE_PHDR_STOP;
    }
  }
  return DL_ITERATE_PHDR_STOP;
}

static int find_signature_in_data_sections() {
  int res = 0;
  dl_iterate_phdr(sections_cb, &res);
  return res;
}

/**
 * @brief Try to exploit the linker\loader to find a symbol that is
 * 'unique[ish]' to dotnet
 */
int dotnet_match() {
  DD_STAGE(DOTNET_MATCH);

  return find_signature_in_data_sections();
}

int dotnet_get_version(__attribute__((unused)) semver_t *dotnet_version_out) {
  if (!dotnet_version_out) {
    return 0;
  }

  if (!dotnet_signature) {
    INIT_VERSION_TO_ZERO(dotnet_version_out);
    return 0;
  }

  char *dotnet_version_ptr = strchr((char *)&dotnet_signature->version, ' ') + 1;
  if (dotnet_version_ptr == (char *)0x1) {  // we couldn't find "@(#)Version 8.0"
    INIT_VERSION_TO_ZERO(dotnet_version_out);
    return 0;
  }
  int res = semver_from_string(dotnet_version_ptr, dotnet_version_out);
  return res;
}

int dotnet_get_version_string(char *out, size_t out_max_len) {
  DD_STAGE(DOTNET_GET_VERSION_STRING);

  semver_t dotnet_version;

  if (out_max_len < 1 || !out || !dotnet_get_version(&dotnet_version)) {
    return 0;
  }

  return semver_to_string(out, out_max_len, &dotnet_version);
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
      package_path_buf, "datadog-apm-library-dotnet", DOTNET_SO, (const char *[]){"dotnet", NULL}
  );

  if (!package_path) {
    DD_LOG_INFO("dotnet package path not found");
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

language_operations const dotnet_operations = {
    .codename = "dotnet",
    .get_version_semver = dotnet_get_version,
    .get_version_string = dotnet_get_version_string,
    .is_match = dotnet_match,
    .inject = dotnet_inject,
};
