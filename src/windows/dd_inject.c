#include <windows.h>
// clang-format off
#include "forbidden.h"
// clang-format on

#include <dd/configuration.h>
#include <dd/log.h>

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
      DD_LOG_INFO("DllMain: DLL_PROCESS_ATTACH");
      config_init();
      instrument_java();
      instrument_dotnet();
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
VOID ExportedFunction(void) {
  // Empty function - exists only for import resolution
}
