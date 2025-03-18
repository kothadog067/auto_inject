// dllmain.cpp : Defines the entry point for the DLL application.

#include <Windows.h>
#include <stdlib.h>
#include <winternl.h>
#include "debug.h"
#include "dotnet.h"

BOOL APIENTRY DllMain(HMODULE hModule, DWORD ul_reason_for_call, LPVOID lpReserved) {
  AppType appType = 0;
  switch (ul_reason_for_call) {
    case DLL_PROCESS_ATTACH:
      appType = ProcessAppType();

      switch (appType) {
        case AppTypeNative:
          OutputDebugString_Nt(L"process is a native app\n");
          break;
        case AppTypeCore:
        case AppTypeFramework:
          OutputDebugString_Nt(L"process is a .net app\n");
          _putenv_s("TEST_VARIABLE", "TEST_SUCCESS");
          break;
      }
      break;
    case DLL_THREAD_ATTACH:
      break;
    case DLL_THREAD_DETACH:
      break;
    case DLL_PROCESS_DETACH:
      break;
  }
  return TRUE;
}

__declspec(dllexport) void Dummy() {

}