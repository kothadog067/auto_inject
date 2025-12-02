#include <windows.h>

#include <dd/configuration.h>
#include <dd/crashtracker.h>
#include <dd/log.h>
#include <dd/process.h>
#include <dd/telemetry.h>
#include <dd/workload_selection.h>

#include "dotnet.h"
#include "java.h"

/**
 * @brief DLL entry point.
 *
 * @param[in] HinstDLL Handle to the DLL module
 * @param[in] FdwReason Reason for calling the function
 * @param[in] LpvReserved Reserved parameter
 *
 * @return TRUE on success, FALSE on failure
 */
_Must_inspect_result_ _Success_(return != FALSE) BOOL APIENTRY
    DllMain(_In_ HMODULE HinstDLL, _In_ DWORD FdwReason, _In_opt_ LPVOID LpvReserved) {
  UNREFERENCED_PARAMETER(HinstDLL);
  UNREFERENCED_PARAMETER(LpvReserved);

  switch (FdwReason) {
    case DLL_PROCESS_ATTACH:
      // Process is attaching to the DLL
      DD_LOG_INFO("datadog injector version: %s", INJECT_VERSION);
      config_init();
      crashtracker_init();

      workload_selection_init();
      // From this point on it's safe to query workload selection (ie: wls_allow_injection())

      if (!process_init()) {
        DD_LOG_ERROR("failed to initialize process module");
        break;
      }

      DD_LOG_DEBUG("main executable path: '%s'", process_main_exec_path());

      // check right before instrumentation
      if (!wls_allow_injection(true)) {
        DD_LOG_INFO("Workload selection denied injection");
        break;
      }

      bool injected = false;
      injected |= instrument_java();
      injected |= instrument_dotnet();
      if (injected) {
        TELEMETRY_INCR("inject.success");
      }

      workload_selection_teardown();
      process_teardown();
      break;

    case DLL_THREAD_ATTACH:
    case DLL_THREAD_DETACH:
    case DLL_PROCESS_DETACH:
    default:
      break;
  }

  return TRUE;
}

/**
 * @brief Dummy function for ordinal export.
 *
 * @details
 * This function is exported at ordinal #1 to satisfy import resolution
 * from the injected import directory entry. The function does nothing
 * but allows the PE loader to successfully resolve the import.
 */
__declspec(dllexport) VOID ExportedFunction(void) {
  // Empty function - exists only for import resolution
}
