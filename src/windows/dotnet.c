#include <windows.h>

#include "dotnet.h"

#include <dd/languages.h>
#include <dd/log.h>
#include <dd/process.h>
#include <dd/strings.h>
#include <dd/telemetry.h>
#include <dd/workload_selection.h>
#include <stdbool.h>

#include "memmem.h"
#include "pe.h"

#define CORECLR_PROFILER_GUID "{846F5F1C-F9AE-4B07-969E-05C26BC060D8}"

static version_tuple_t version = {.init = false};

static const uint8_t bundle_signature[] = {0x8b, 0x12, 0x02, 0xb9, 0x6a, 0x61, 0x20, 0x38,
                                           0x72, 0x7b, 0x93, 0x02, 0x14, 0xd7, 0xa0, 0x32,
                                           0x13, 0xf5, 0xb9, 0xe6, 0xef, 0xae, 0x33, 0x18,
                                           0xee, 0x3b, 0x2d, 0xce, 0x24, 0xb3, 0x6a, 0xae};

static bool is_iis_process(const char *exec_name) {
  return _stricmp(exec_name, "w3wp.exe") == 0 || _stricmp(exec_name, "iisexpress.exe") == 0;
}

static bool is_dotnet_process(const char *exec_name) {
  if (_stricmp(exec_name, "dotnet.exe") == 0) {
    return true;
  };

  PE pe;
  __try {
    if (!pe_current_process(&pe)) {
      DD_LOG_DEBUG("Could not retrieve the current process PE");
      return false;
    }

    // First check if the process is a .NET Framework since it does not require to search for a
    // pattern in the in-memory PE.
    // For .NET Framework, the PE contains a .NET Metadata Directory and a dependencies on
    // `mscoree.dll`. This allow the loader to fire a specific sequence that will call the
    // `_CorExeMain` function inside `mscoree.dll`, which in turn will initialize the CLR, load the
    // assembly then does an jump to the IAT entrypoint.
    //
    // Resources:
    // <https://www.red-gate.com/simple-talk/blogs/anatomy-of-a-net-assembly-the-clr-loader-stub/>
    if (pe.nt_headers->OptionalHeader.NumberOfRvaAndSizes >= IMAGE_DIRECTORY_ENTRY_COM_DESCRIPTOR &&
        pe.nt_headers->OptionalHeader.DataDirectory[IMAGE_DIRECTORY_ENTRY_COM_DESCRIPTOR]
                .VirtualAddress != 0) {
      return true;
    }

    // Search for .NET Core Bundle signature in the `.data` section.
    //
    // Resources:
    // <https://github.com/Freakness109/ILSpy/blob/11ec27c2bb0d6176e05011dfee695e37606394c7/ICSharpCode.Decompiler/SingleFileBundle.cs#L40-L46>
    PIMAGE_SECTION_HEADER data_section = pe_find_section(pe, ".data");
    if (data_section == NULL) {
      return false;
    }

    BYTE *data_section_start = pe_addr(pe) + data_section->VirtualAddress;

    void *maybe_bundle_signature = memmem(
        (void *)data_section_start, data_section->Misc.VirtualSize, (void *)bundle_signature,
        ARRAYSIZE(bundle_signature)
    );

    if (maybe_bundle_signature != NULL) {
      return true;
    }
  } __except (
      GetExceptionCode() == EXCEPTION_ACCESS_VIOLATION ? EXCEPTION_EXECUTE_HANDLER
                                                       : EXCEPTION_CONTINUE_SEARCH
  ) {
    DD_LOG_WARNING("PE manipulation hit an Access Violation");
    return false;
  }

  return false;
}

static const char *get_dotnet_dll(const args_t *args) {
  if (!args || args->argc < 2) {
    return NULL;
  }

  const char *dll_arg = args->argv[1];

  if (dll_arg && strcmp(dll_arg, "exec") == 0) {
    if (args->argc < 3) {
      return NULL;
    }

    dll_arg = args->argv[2];
  }

  if (!str_ends_with_icase(dll_arg, ".dll")) {
    return NULL;
  }

  return path_basename(dll_arg);
}

static const char *get_application_pool(const args_t *args) {
  const char *exec_name = process_exe();
  if (!exec_name || exec_name[0] == '\0') {
    DD_LOG_DEBUG("Could not determine process executable name");
    return NULL;
  }

  if (!is_iis_process(exec_name)) {
    return NULL;
  }

  static char app_pool_id[MAX_PATH] = {0};
  DWORD result = GetEnvironmentVariableA("APP_POOL_ID", app_pool_id, MAX_PATH);

  if (result > 0 && result < sizeof(app_pool_id)) {
    return app_pool_id;
  }

  bool found_ap = false;
  for (int i = 0; i < args->argc; i++) {
    char *arg = args->argv[i];
    if (!arg) {
      return NULL;
    }

    if (!found_ap) {
      if (strcmp(arg, "-ap") == 0) {
        found_ap = true;
      }
    } else {
      if (!str_empty(arg)) {
        return arg;
      }
    }
  }
  return NULL;
}

int dotnet_populate_evaluators(void) {
  const char *exec_name = process_exe();
  if (!exec_name || exec_name[0] == '\0') {
    DD_LOG_DEBUG("Could not determine process executable name");
    return -1;
  }

  if (is_iis_process(exec_name)) {
    wls_action_set_injection_default(PLCS_EVAL_RESULT_TRUE);
  } else {
    wls_action_set_injection_default(PLCS_EVAL_RESULT_FALSE);
  }

  const args_t *args = process_get_args();
  if (!args) {
    DD_LOG_DEBUG("failed to get process arguments for .NET workload selection");
    return -1;
  }

  wls_set_iis_application_pool(get_application_pool(args));

  if (_stricmp(exec_name, "dotnet.exe") == 0) {
    wls_set_language_entrypoint_file(get_dotnet_dll(args));
  } else {
    wls_set_language_entrypoint_file(NULL);
  }

  return 0;
}

bool instrument_dotnet(void) {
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

static bool dotnet_match(void) {
  const char *exec_name = process_exe();
  if (!exec_name || exec_name[0] == '\0') {
    DD_LOG_DEBUG("Could not determine process executable name");
    return false;
  }

  bool res = is_iis_process(exec_name) || is_dotnet_process(exec_name);
  if (!res) {
    DD_LOG_DEBUG("Not a .NET process, skipping .NET instrumentation");
    return false;
  }
  DD_LOG_DEBUG("Detected .NET process");

  version.init = true;

  return res;
}

static void dotnet_version_extraction(version_tuple_t *ver) {
  // TODO: implement
  ver->init = true;
}

static const version_tuple_t *dotnet_get_version(void) {
  if (!version.init) {
    dotnet_version_extraction(&version);
  }
  return (const version_tuple_t *)&version;
}

static bool dotnet_inject(void) {
  if (instrument_dotnet()) {
    TELEMETRY_INCR("inject.success");
    return true;
  }
  return false;
}

static const char *dotnet_get_requirements_path(void) {
  char package_path[MAX_PATH] = {0};
  if (language_package_path(package_path, "dotnet", "version", NULL)) {
    return language_resolve_requirements_path(package_path, "dotnet");
  }
  return language_resolve_requirements_path(NULL, "dotnet");
}

language_operations const dotnet_operations = {
    .codename = "dotnet",
    .get_version = dotnet_get_version,
    .is_match = dotnet_match,
    .inject = dotnet_inject,
    .update_workload_selection = dotnet_populate_evaluators,
    .get_requirements_path = dotnet_get_requirements_path,
};
