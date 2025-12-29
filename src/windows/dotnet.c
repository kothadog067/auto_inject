#include <windows.h>

#include "dotnet.h"

#include <dd/languages.h>
#include <dd/log.h>
#include <dd/process.h>
#include <dd/strings.h>
#include <dd/telemetry.h>
#include <stdbool.h>

#define CORECLR_PROFILER_GUID "{846F5F1C-F9AE-4B07-969E-05C26BC060D8}"

static const char *get_dotnet_dll(args_t *args) {
  if (!args) {
    return NULL;
  }

  if (args->argc < 2) {
    return NULL;
  }

  if (strcmp(args->argv[0], "dotnet") != 0 && strcmp(args->argv[0], "dotnet.exe") != 0) {
    return NULL;
  }

  const char *dll_arg = args->argv[1];

  if (strcmp(args->argv[1], "exec") == 0) {
    if (args->argc < 3) {
      return NULL;
    }

    dll_arg = args->argv[2];
  }

  if (dll_arg[0] == '\0' || _stricmp(dll_arg + strlen(dll_arg) - 4, ".dll") != 0) {
    return NULL;
  }

  const char *filename = strrchr(dll_arg, '\\');
  if (!filename) {
    filename = strrchr(dll_arg, '/');
  }

  return filename ? filename + 1 : dll_arg;
}

static char *get_application_pool(args_t *args) {
  static char app_pool_id[MAX_PATH] = {0};
  DWORD result = GetEnvironmentVariableA("APP_POOL_ID", app_pool_id, MAX_PATH);

  if (result > 0 && result < sizeof(app_pool_id)) {
    return app_pool_id;
  }

  for (size_t i = 0; i < args->argc; i++) {
    const char *arg = args->argv[i];
    if (strcmp(arg, "-ap") == 0) {
      if (i + 1 >= args->argc)
        return NULL;
      if (args->argv[i + 1][0] == '\0')
        return NULL;
      return args->argv[i + 1];
    }
  }

  return NULL;
}

int dotnet_populate_evaluators() {
  args_t *args = process_get_args();
  if (!args) {
    DD_LOG_DEBUG("failed to get process arguments for .NET workload selection");
    return -1;
  }

  wls_set_process_runtime("dotnet");
  wls_set_process_exe(process_exe());
  wls_set_iis_application_pool(get_application_pool(args));
  wls_set_language_entrypoint_file(get_dotnet_dll(args));

  return 0;
}
static version_tuple_t version = {.init = false};
const char *get_dotnet_dll(args_t *args) {
  if (!args) {
    return NULL;
  }

  if (args->argc < 2) {
    return NULL;
  }

  if (strcmp(args->argv[0], "dotnet") != 0 && strcmp(args->argv[0], "dotnet.exe") != 0) {
    return NULL;
  }

  const char *dll_arg = args->argv[1];

  if (strcmp(args->argv[1], "exec") == 0) {
    if (args->argc < 3) {
      return NULL;
    }

    dll_arg = args->argv[2];
  }

  if (dll_arg[0] == '\0' || _stricmp(dll_arg + strlen(dll_arg) - 4, ".dll") != 0) {
    return NULL;
  }

  const char *filename = strrchr(dll_arg, '\\');
  if (!filename) {
    filename = strrchr(dll_arg, '/');
  }

  return filename ? filename + 1 : dll_arg;
}

static char *get_application_pool(args_t *args) {
  static char app_pool_id[MAX_PATH] = {0};
  DWORD result = GetEnvironmentVariableA("APP_POOL_ID", app_pool_id, MAX_PATH);

  if (result > 0 && result < sizeof(app_pool_id)) {
    return app_pool_id;
  }

  for (size_t i = 0; i < args->argc; i++) {
    const char *arg = args->argv[i];
    if (strcmp(arg, "-ap") == 0) {
      if (i + 1 >= args->argc)
        return NULL;
      if (args->argv[i + 1][0] == '\0')
        return NULL;
      return args->argv[i + 1];
    }
  }

  return NULL;
}

int dotnet_populate_evaluators() {
  args_t *args = process_get_args();
  if (!args) {
    DD_LOG_DEBUG("failed to get process arguments for .NET workload selection");
    return -1;
  }

  wls_set_process_runtime("dotnet");
  wls_set_process_exe(process_exe());
  wls_set_iis_application_pool(get_application_pool(args));
  wls_set_language_entrypoint_file(get_dotnet_dll(args));

  return 0;
}
static version_tuple_t version = {.init = false};
const char *get_dotnet_dll(args_t *args) {
  if (!args) {
    return NULL;
  }

  if (args->argc < 2) {
    return NULL;
  }

  if (strcmp(args->argv[0], "dotnet") != 0 && strcmp(args->argv[0], "dotnet.exe") != 0) {
    return NULL;
  }

  const char *dll_arg = args->argv[1];

  if (strcmp(args->argv[1], "exec") == 0) {
    if (args->argc < 3) {
      return NULL;
    }

    dll_arg = args->argv[2];
  }

  if (dll_arg[0] == '\0' || _stricmp(dll_arg + strlen(dll_arg) - 4, ".dll") != 0) {
    return NULL;
  }

  const char *filename = strrchr(dll_arg, '\\');
  if (!filename) {
    filename = strrchr(dll_arg, '/');
  }

  return filename ? filename + 1 : dll_arg;
}

int dotnet_populate_evaluators() {
  args_t *args = process_get_args();
  if (!args) {
    DD_LOG_DEBUG("failed to get process arguments for .NET workload selection");
    return -1;
  }

  const char *dll_entrypoint = get_dotnet_dll(args);
  if (!dll_entrypoint) {
    DD_LOG_DEBUG("no .NET DLL entrypoint found");
    return -1;
  }

  wls_set_language_entrypoint_dll(dll_entrypoint);
  


  return 0;
}

bool instrument_dotnet() {
  DD_LOG_INFO("Instrumenting .NET");
  char package_path[MAX_PATH] = {0};
  char libraryPath[MAX_PATH] = {0};
  char profilerPath32[MAX_PATH] = {0};
  char profilerPath64[MAX_PATH] = {0};

  // Get the .NET tracer home directory
  if (!language_package_path(package_path, "dotnet", "version", NULL)) {
    DD_LOG_ERROR("Failed to get .NET tracer home directory");
    return false;
  }

  if (!snprintf_safer(libraryPath, MAX_PATH, "%s\\library", package_path)) {
    DD_LOG_ERROR("Failed to construct library path");
    return false;
  }

  if (!snprintf_safer(
          profilerPath32, MAX_PATH, "%s\\win-x86\\Datadog.Trace.ClrProfiler.Native.dll", libraryPath
      )) {
    DD_LOG_ERROR("Failed to construct 32-bit profiler path");
    return false;
  }

  if (!snprintf_safer(
          profilerPath64, MAX_PATH, "%s\\win-x64\\Datadog.Trace.ClrProfiler.Native.dll", libraryPath
      )) {
    DD_LOG_ERROR("Failed to construct 64-bit profiler path");
    return false;
  }

  // .NET tracer home directory
  if (!SetEnvironmentVariableA("DD_DOTNET_TRACER_HOME", libraryPath)) {
    DD_LOG_ERROR("Failed to set DD_DOTNET_TRACER_HOME environment variable");
    return false;
  }

  // .NET Core
  if (!SetEnvironmentVariableA("CORECLR_ENABLE_PROFILING", "1")) {
    DD_LOG_ERROR("Failed to set CORECLR_ENABLE_PROFILING environment variable");
    return false;
  }

  if (!SetEnvironmentVariableA("CORECLR_PROFILER", CORECLR_PROFILER_GUID)) {
    DD_LOG_ERROR("Failed to set CORECLR_PROFILER environment variable");
    return false;
  }

  if (!SetEnvironmentVariableA("CORECLR_PROFILER_PATH_32", profilerPath32)) {
    DD_LOG_ERROR("Failed to set CORECLR_PROFILER_PATH_32 environment variable");
    return false;
  }

  if (!SetEnvironmentVariableA("CORECLR_PROFILER_PATH_64", profilerPath64)) {
    DD_LOG_ERROR("Failed to set CORECLR_PROFILER_PATH_64 environment variable");
    return false;
  }

  if (!SetEnvironmentVariableA("COR_ENABLE_PROFILING", "1")) {
    DD_LOG_ERROR("Failed to set COR_ENABLE_PROFILING environment variable");
    return false;
  }

  // .NET Framework
  if (!SetEnvironmentVariableA("COR_PROFILER", CORECLR_PROFILER_GUID)) {
    DD_LOG_ERROR("Failed to set COR_PROFILER environment variable");
    return false;
  }

  if (!SetEnvironmentVariableA("COR_PROFILER_PATH_32", profilerPath32)) {
    DD_LOG_ERROR("Failed to set COR_PROFILER_PATH_32 environment variable");
    return false;
  }

  if (!SetEnvironmentVariableA("COR_PROFILER_PATH_64", profilerPath64)) {
    DD_LOG_ERROR("Failed to set COR_PROFILER_PATH_64 environment variable");
    return false;
  }

  DD_LOG_INFO(".NET tracing enabled");

  return true;
}

bool dotnet_match() {
  const char *exec_name = process_exe();
  if (!exec_name || exec_name[0] == '\0') {
    DD_LOG_DEBUG("Could not determine process executable name");
    return false;
  }

  bool res = _stricmp(exec_name, "w3wp.exe") == 0 || _stricmp(exec_name, "iisexpress.exe") == 0;
  if (!res) {
    DD_LOG_DEBUG("Not running in IIS, skipping .NET instrumentation");
    return false;
  }

  version.init = true;

  return res;
}

void dotnet_version_extraction(version_tuple_t *ver) {
  // TODO: implement
  ver->init = true;
}

const version_tuple_t *dotnet_get_version(void) {
  if (!version.init) {
    dotnet_version_extraction(&version);
  }
  return (const version_tuple_t *)&version;
}

void dotnet_inject() {
  if (instrument_dotnet()) {
    TELEMETRY_INCR("inject.success");
  }
}

language_operations const dotnet_operations = {
    .codename = "dotnet",
    .get_version = dotnet_get_version,
    .is_match = dotnet_match,
    .inject = dotnet_inject,
    .update_workload_selection = dotnet_populate_evaluators,
};
