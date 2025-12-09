#define _GNU_SOURCE

#include <dd/arena.h>
#include <dd/envs_injector.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/platform.h>
#include <sys/stat.h>

#include "../lang/dotnet/dotnet.h"

#include "mocks/mock_confstr.h"

#include "test.h"
#include "utils.h"

#define ARRAY_LENGTH(arr) (sizeof(arr) / sizeof(arr[0]))

typedef struct {
  const char *lib_version;
  const char *installation_location;
  platform_os_type os;
  const char *os_str;
  platform_libc_flavor libc;
  platform_architecture_type arch;
  const char *arch_str;
} dotnet_core_environment_info;

typedef struct {
  const char *name;
  const char *value;
} env_expected_t;

struct lang_dotnet {
  char c;
};

env_t *dotnet_inject_envs(arena_t *arena, const char *package_path);
bool dotnet_inject_ignore();
const char *dotnet_core_CLR_profiler_path(arena_t *arena, dotnet_core_environment_info *env);
const char *dotnet_core_ld_preload_path(arena_t *arena, dotnet_core_environment_info *env);

UTEST_F_SETUP(lang_dotnet) {
  SUPRESS_UNUSED_WARNING();
  platform_init(NULL);

  // create binary_dll directory with a .dll file and a binary file
  char binary_dll_directory_path[PATH_MAX];
  snprintf(binary_dll_directory_path, PATH_MAX, "%s/binary_dll", TESTS_TEMP_DIR);
  mkdir(binary_dll_directory_path, 0700);

  char is_dotnet_dll_path[PATH_MAX];
  snprintf(is_dotnet_dll_path, PATH_MAX, "%s/binary_dll/is_dot_net.dll", TESTS_TEMP_DIR);
  FILE *is_dotnet_dll_file = fopen(is_dotnet_dll_path, "w");
  ASSERT_NE((intptr_t)is_dotnet_dll_file, (intptr_t)NULL);
  fprintf(is_dotnet_dll_file, "asdf");
  fclose(is_dotnet_dll_file);

  char is_dotnet_bin_path[PATH_MAX];
  snprintf(is_dotnet_bin_path, PATH_MAX, "%s/binary_dll/is_dot_net", TESTS_TEMP_DIR);
  FILE *is_dotnet_bin_file = fopen(is_dotnet_bin_path, "w");
  ASSERT_NE((intptr_t)is_dotnet_bin_file, (intptr_t)NULL);
  fprintf(is_dotnet_bin_file, "asdf");
  fclose(is_dotnet_bin_file);

  // create binary_dll_instrumented directory with a .dll file and a binary file
  char binary_dll_instrumented_directory_path[PATH_MAX];
  snprintf(
      binary_dll_instrumented_directory_path, PATH_MAX, "%s/binary_dll_instrumented", TESTS_TEMP_DIR
  );
  mkdir(binary_dll_instrumented_directory_path, 0700);

  char is_dotnet_instrumented_dll_path[PATH_MAX];
  snprintf(
      is_dotnet_instrumented_dll_path, PATH_MAX, "%s/binary_dll_instrumented/is_dot_net.dll",
      TESTS_TEMP_DIR
  );
  FILE *is_dotnet_instrumented_dll_file = fopen(is_dotnet_instrumented_dll_path, "w");
  ASSERT_NE((intptr_t)is_dotnet_instrumented_dll_file, (intptr_t)NULL);
  fprintf(is_dotnet_instrumented_dll_file, "Datadog.Trace.ClrProfiler.Native");
  fclose(is_dotnet_instrumented_dll_file);

  char is_dotnet_instrumented_bin_path[PATH_MAX];
  snprintf(
      is_dotnet_instrumented_bin_path, PATH_MAX, "%s/binary_dll_instrumented/is_dot_net",
      TESTS_TEMP_DIR
  );
  FILE *is_dotnet_instrumented_bin_file = fopen(is_dotnet_instrumented_bin_path, "w");
  ASSERT_NE((intptr_t)is_dotnet_instrumented_bin_file, (intptr_t)NULL);
  fprintf(is_dotnet_instrumented_bin_file, "asdf");
  fclose(is_dotnet_instrumented_bin_file);
}

UTEST_F_TEARDOWN(lang_dotnet) {
  SUPRESS_UNUSED_WARNING();
  set_language(NULL);
}

void set_config(log_level level, log_sink sinks);

UTEST_F(lang_dotnet, dotnet_core_CLR) {
  SUPRESS_UNUSED_WARNING();

  set_config(LOG_DEBUG, LOG_SINK_STDOUT);

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  struct {
    dotnet_core_environment_info env_info;
    const char *clr_profiler_path;
  } tests[] = {
      // bad version
      {
          .env_info =
              {
                  .lib_version = "fadslkfsdl",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .clr_profiler_path = NULL,
      },
      // pre-2.56.0 musl arm64 (unsupported)
      {
          .env_info =
              {
                  .lib_version = "2.55.10",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_AARCH64,
                  .arch_str = "arm64",
              },
          .clr_profiler_path = NULL,
      },
      // post-2.56.0 musl arm64 (unsupported)
      {
          .env_info =
              {
                  .lib_version = "2.56.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_AARCH64,
                  .arch_str = "arm64",
              },
          .clr_profiler_path = NULL,
      },
      // pre-2.56.0 musl amd64
      {
          .env_info =
              {
                  .lib_version = "2.55.10",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .clr_profiler_path = "/some/path/Datadog.Trace.ClrProfiler.Native.so",
      },
      // post-2.56.0 musl amd64
      {
          .env_info =
              {
                  .lib_version = "2.56.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .clr_profiler_path = "/some/path/linux-musl-x64/Datadog.Trace.ClrProfiler.Native.so",
      },
      // pre-2.56.0 glibc amd64
      {
          .env_info =
              {
                  .lib_version = "2.55.10",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_GLIBC,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .clr_profiler_path = "/some/path/Datadog.Trace.ClrProfiler.Native.so",
      },
      // post-2.56.0 glibc amd64
      {
          .env_info =
              {
                  .lib_version = "2.60.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_GLIBC,
                  .arch = ARCH_AARCH64,
                  .arch_str = "arm64",
              },
          .clr_profiler_path = "/some/path/linux-arm64/Datadog.Trace.ClrProfiler.Native.so",
      },
      // post-3.0 glibc amd64
      {
          .env_info =
              {
                  .lib_version = "3.5.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_GLIBC,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .clr_profiler_path = "/some/path/Datadog.Trace.ClrProfiler.Native.so",
      },
      // post-3.0 musl amd64
      {
          .env_info =
              {
                  .lib_version = "3.5.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .clr_profiler_path = "/some/path/Datadog.Trace.ClrProfiler.Native.so",
      },
      // post-3.0 (pre-3.2) musl arm64 (unsupported)
      {
          .env_info =
              {
                  .lib_version = "3.1.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_AARCH64,
                  .arch_str = "arm64",
              },
          .clr_profiler_path = NULL,
      },
      // post-3.2 musl arm64
      {
          .env_info =
              {
                  .lib_version = "3.5.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_AARCH64,
                  .arch_str = "arm64",
              },
          .clr_profiler_path = "/some/path/Datadog.Trace.ClrProfiler.Native.so",
      },
      // missing version (assume root folder)
      {
          .env_info =
              {
                  .lib_version = "",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_GLIBC,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .clr_profiler_path = "/some/path/Datadog.Trace.ClrProfiler.Native.so",
      },
  };

  for (size_t i = 0; i < ARRAY_LENGTH(tests); i++) {
    const char *clr_profiler_path = dotnet_core_CLR_profiler_path(&arena, &tests[i].env_info);
    if (!clr_profiler_path) {
      ASSERT_TRUE(tests[i].clr_profiler_path == NULL);
    } else {
      ASSERT_STREQ(tests[i].clr_profiler_path, clr_profiler_path);
    }
  }
}

UTEST_F(lang_dotnet, dotnet_core_ld_preload) {
  SUPRESS_UNUSED_WARNING();

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  struct {
    dotnet_core_environment_info env_info;
    const char *ld_preload_path;
  } tests[] = {
      // bad version
      {
          .env_info =
              {
                  .lib_version = "fadslkfsdl",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .ld_preload_path = NULL,
      },
      // pre-2.56.0 musl arm64 (unsupported)
      {
          .env_info =
              {
                  .lib_version = "2.55.10",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_AARCH64,
              },
          .ld_preload_path = NULL,
      },
      // post-2.56.0 musl arm64 (unsupported)
      {
          .env_info =
              {
                  .lib_version = "2.59.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_AARCH64,
                  .arch_str = "arm64",
              },
          .ld_preload_path = NULL,
      },
      // post-3.0 (pre-3.2) musl amd64 (unsupported)
      {
          .env_info =
              {
                  .lib_version = "3.1.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_AARCH64,
                  .arch_str = "arm64",
              },
          .ld_preload_path = NULL,
      },
      // post-3.2 musl amd64
      {
          .env_info =
              {
                  .lib_version = "3.5.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_AARCH64,
                  .arch_str = "arm64",
              },
          .ld_preload_path = "/some/path/continuousprofiler/Datadog.Linux.ApiWrapper.x64.so",
      },
      // pre-2.56.0 musl amd64 (unsupported)
      {
          .env_info =
              {
                  .lib_version = "2.55.10",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .ld_preload_path = NULL,
      },
      // post-2.56.0 musl amd64 (unsupported)
      {
          .env_info =
              {
                  .lib_version = "2.56.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .ld_preload_path = NULL,
      },
      // post-3.0.0 musl amd64
      {
          .env_info =
              {
                  .lib_version = "3.0.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .ld_preload_path = "/some/path/continuousprofiler/Datadog.Linux.ApiWrapper.x64.so",
      },
      // pre-2.56.0 glibc amd64 (unsupported)
      {
          .env_info =
              {
                  .lib_version = "2.55.10",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_GLIBC,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .ld_preload_path = NULL,
      },
      // post-2.56.0 glibc arm64 (unsupported)
      {
          .env_info =
              {
                  .lib_version = "2.60.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_GLIBC,
                  .arch = ARCH_AARCH64,
                  .arch_str = "arm64",
              },
          .ld_preload_path = NULL,
      },
      // post-3.0 glibc amd64
      {
          .env_info =
              {
                  .lib_version = "3.5.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_GLIBC,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .ld_preload_path = "/some/path/continuousprofiler/Datadog.Linux.ApiWrapper.x64.so",
      },
      // post-3.0 musl amd64
      {
          .env_info =
              {
                  .lib_version = "3.5.0",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_MUSL,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .ld_preload_path = "/some/path/continuousprofiler/Datadog.Linux.ApiWrapper.x64.so",
      },
      // missing version (unsupported)
      {
          .env_info =
              {
                  .lib_version = "",
                  .installation_location = "/some/path",
                  .os = PLATFORM_LINUX,
                  .os_str = "linux",
                  .libc = LIBC_GLIBC,
                  .arch = ARCH_X86_64,
                  .arch_str = "x64",
              },
          .ld_preload_path = NULL,
      },
  };

  for (size_t i = 0; i < ARRAY_LENGTH(tests); i++) {
    const char *ld_preload_path = dotnet_core_ld_preload_path(&arena, &tests[i].env_info);
    if (!ld_preload_path) {
      ASSERT_TRUE(tests[i].ld_preload_path == NULL);
    } else {
      ASSERT_STREQ(tests[i].ld_preload_path, ld_preload_path);
    }
  }
}

UTEST_F(lang_dotnet, inject_envs_no_version) {
  SUPRESS_UNUSED_WARNING();

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  env_t *envs = dotnet_inject_envs(&arena, "/opt/datadog/apm/library/dotnet");
  ASSERT_EQ(envs_count(envs), (size_t)4);

  env_expected_t envs_expected[] = {
      {"CORECLR_PROFILER_PATH",
       "/opt/datadog/apm/library/dotnet/Datadog.Trace.ClrProfiler.Native.so"},
      {"CORECLR_PROFILER", "{846F5F1C-F9AE-4B07-969E-05C26BC060D8}"},
      {"CORECLR_ENABLE_PROFILING", "1"},
      {"DD_DOTNET_TRACER_HOME", "/opt/datadog/apm/library/dotnet"},
  };

  // Verify the 4 expected environment variables
  for (size_t i = 0; i < ARRAY_LENGTH(envs_expected); i++) {
    ASSERT_STREQ(envs_expected[i].name, envs->name);
    ASSERT_STREQ(envs_expected[i].value, envs->value);
    envs = envs->next;
  }

  // Should NOT have LD_PRELOAD since no version
  ASSERT_TRUE(envs == NULL);
}

UTEST_F(lang_dotnet, inject_envs_version_3_0_glibc) {
  SUPRESS_UNUSED_WARNING();
  set_config(LOG_DEBUG, LOG_SINK_STDOUT);

  // Test 3.0.0 with glibc - should include LD_PRELOAD
  set_sdk_version("3.0.0");
  set_global_conf_glibc_string("glibc 2.17");

  uint8_t buffer[65536] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  env_t *envs = dotnet_inject_envs(&arena, "/opt/datadog/apm/library/dotnet");
  ASSERT_EQ(envs_count(envs), (size_t)5);  // Includes LD_PRELOAD for >= 3.0.0

  env_expected_t envs_expected[] = {
      {"LD_PRELOAD",
       "/opt/datadog/apm/library/dotnet/continuousprofiler/Datadog.Linux.ApiWrapper.x64.so"},
      {"CORECLR_PROFILER_PATH",
       "/opt/datadog/apm/library/dotnet/Datadog.Trace.ClrProfiler.Native.so"},
      {"CORECLR_PROFILER", "{846F5F1C-F9AE-4B07-969E-05C26BC060D8}"},
      {"CORECLR_ENABLE_PROFILING", "1"},
      {"DD_DOTNET_TRACER_HOME", "/opt/datadog/apm/library/dotnet"},
  };

  for (size_t i = 0; i < ARRAY_LENGTH(envs_expected); i++) {
    ASSERT_STREQ(envs_expected[i].name, envs->name);
    ASSERT_STREQ(envs_expected[i].value, envs->value);
    envs = envs->next;
  }
}

UTEST_F(lang_dotnet, match_builtin_ignore) {
  SUPRESS_UNUSED_WARNING();

  args_t args = {.argc = 1, .argv = (char *[]){(char *)"dotnet"}};
  set_process_args(args);

  ASSERT_TRUE(dotnet_inject_ignore());
}

UTEST_F(lang_dotnet, match_nothing) {
  SUPRESS_UNUSED_WARNING();

  args_t args = {.argc = 2, .argv = (char *[]){(char *)"dotnet", (char *)"MinimalWebApp.dll"}};
  set_process_args(args);

  ASSERT_FALSE(dotnet_inject_ignore());
}

UTEST_F(lang_dotnet, match_nothing_with_build_as_run_parameter) {
  SUPRESS_UNUSED_WARNING();

  args_t args = {
      .argc = 2,
      .argv =
          (char *[]){(char *)"dotnet", (char *)"run", (char *)"--", (char *)"-p", (char *)"build"}
  };
  set_process_args(args);

  ASSERT_FALSE(dotnet_inject_ignore());
}

UTEST_F(lang_dotnet, no_ignore_binary_dll) {
  SUPRESS_UNUSED_WARNING();

  char binary_path[PATH_MAX];
  snprintf(binary_path, PATH_MAX, "%s/binary_dll/is_dot_net", TESTS_TEMP_DIR);

  args_t args = {.argc = 1, .argv = (char *[]){(char *)binary_path}};
  set_process_args(args);

  ASSERT_FALSE(dotnet_inject_ignore());
}

UTEST_F(lang_dotnet, ignore_binary_dll_instrumented) {
  SUPRESS_UNUSED_WARNING();

  char binary_path[PATH_MAX];
  snprintf(binary_path, PATH_MAX, "%s/binary_dll_instrumented/is_dot_net", TESTS_TEMP_DIR);

  args_t args = {.argc = 1, .argv = (char *[]){(char *)binary_path}};
  set_process_args(args);

  ASSERT_TRUE(dotnet_inject_ignore());
}
