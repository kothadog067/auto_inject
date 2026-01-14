/**
 * @file main.c
 * @brief Validation process to check if DLL injection occurred successfully.
 * @copyright Copyright 2025-present Datadog, Inc.
 *
 * @details
 * This standalone executable checks if the target DLL has been successfully
 * injected into the current process. Returns 0 on success (DLL found) or 1
 * on failure (DLL not found). Used by functional tests to validate end-to-end
 * driver injection capability.
 */

#include <stdbool.h>
#include <stdio.h>
#include <string.h>
#include <windows.h>

//
// Forward declarations
//
static bool IsDllLoaded(const char *dllName);
static void PrintUsage();

/**
 * @brief Main entry point for validation process.
 * @param argc Number of command line arguments
 * @param argv Command line argument array
 * @return 0 if DLL is injected successfully, 1 if not injected or error
 */
int main(int argc, char *argv[]) {
  // Check for help flag
  if ((argc > 1) && ((strcmp(argv[1], "--help") == 0) || (strcmp(argv[1], "-h") == 0))) {
    PrintUsage();
    return 0;
  }

  // Check if DLL name was provided
  if (argc < 2) {
    printf("ERROR: DLL name not specified\n");
    PrintUsage();
    return 1;
  }

  // Check if target DLL is loaded in our process
  char *dllName = argv[1];
  bool dllFound = IsDllLoaded(dllName);

  if (dllFound) {
    printf("SUCCESS: Target DLL '%s' found in process\n", dllName);
    return 0;
  } else {
    printf("FAILURE: Target DLL '%s' not found in process\n", dllName);
    return 1;
  }
}

/**
 * @brief Checks if the target DLL is loaded in the current process.
 * @param dllName Name of the DLL to check for
 * @return true if DLL is loaded, false otherwise
 */
static bool IsDllLoaded(const char *dllName) {
  HMODULE moduleHandle = GetModuleHandleA(dllName);

  if (moduleHandle != NULL) {
    // DLL is loaded, get some info for verification
    char modulePath[MAX_PATH];
    DWORD pathLength = GetModuleFileNameA(moduleHandle, modulePath, ARRAYSIZE(modulePath));

    if (pathLength > 0) {
      printf("DLL loaded at: %s\n", modulePath);
    }

    return true;
  }

  return false;
}

/**
 * @brief Prints usage information.
 */
static void PrintUsage() {
  printf("validate_injection_process.exe\n");
  printf("\n");
  printf("Description:\n");
  printf("  Checks if the specified DLL has been injected into this process.\n");
  printf("\n");
  printf("Exit Codes:\n");
  printf("  0 - Success: DLL was found (injection worked)\n");
  printf("  1 - Failure: DLL was not found (injection failed)\n");
  printf("\n");
  printf("Usage:\n");
  printf("  validate_injection_process.exe <dll_name> [--help|-h]\n");
  printf("\n");
  printf("Arguments:\n");
  printf("  <dll_name>    Name of the DLL to check for (e.g., test_dll.dll)\n");
  printf("\n");
  printf("Options:\n");
  printf("  --help, -h    Show this help message\n");
  printf("\n");
  printf("Examples:\n");
  printf("  validate_injection_process.exe test_dll.dll\n");
  printf("  validate_injection_process.exe mydll.dll\n");
}
