#include <windows.h>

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
_Must_inspect_result_ _Success_(
    return != FALSE
) BOOL APIENTRY DllMain(_In_ HMODULE HinstDLL, _In_ DWORD FdwReason, _In_opt_ LPVOID LpvReserved) {
  UNREFERENCED_PARAMETER(HinstDLL);
  UNREFERENCED_PARAMETER(LpvReserved);

  switch (FdwReason) {
    case DLL_PROCESS_ATTACH:
      // Process is attaching to the DLL
      DD_LOG_INFO("DllMain: DLL_PROCESS_ATTACH");
      config_init();
      log_init();
      instrument_java();
      instrument_dotnet();
      break;

    case DLL_THREAD_ATTACH:
      // Thread is attaching to the DLL
      break;

    case DLL_THREAD_DETACH:
      // Thread is detaching from the DLL
      break;

    case DLL_PROCESS_DETACH:
      // Process is detaching from the DLL
      break;

    default:
      break;
  }

  return TRUE;
}
