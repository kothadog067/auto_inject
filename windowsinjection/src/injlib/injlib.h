#pragma once
#include <ntddk.h>

#ifdef __cplusplus
extern "C" {
#endif

//////////////////////////////////////////////////////////////////////////
// Definitions.
//////////////////////////////////////////////////////////////////////////

#if DBG
#define InjDbgPrint(Format, ...)                                                                   \
  DbgPrintEx(DPFLTR_IHVDRIVER_ID, DPFLTR_ERROR_LEVEL, Format, __VA_ARGS__)
#else
#define InjDbgPrint(Format, ...)
#endif

//////////////////////////////////////////////////////////////////////////
// Structures.
//////////////////////////////////////////////////////////////////////////

typedef struct _INJ_SETTINGS {
  //
  // Paths to the injected DLL.
  //

  UNICODE_STRING DllPath;

} INJ_SETTINGS, *PINJ_SETTINGS;

typedef struct _INJ_INJECTION_INFO {
  LIST_ENTRY ListEntry;

  //
  // Process ID.
  //

  HANDLE ProcessId;

  //
  // If true, Ntdll has already been loaded
  //

  BOOLEAN IsNtdllLoaded;

  //
  // If true, the process has been already injected.
  //

  BOOLEAN IsInjected;

  //
  // If true, trigger of the queued user APC will be
  // immediately forced upon next kernel->user transition.
  //

  BOOLEAN ForceUserApc;

  //
  // Address of LdrLoadDll routine within ntdll.dll
  //

  PVOID LdrLoadDllRoutineAddress;

} INJ_INJECTION_INFO, *PINJ_INJECTION_INFO;

//////////////////////////////////////////////////////////////////////////
// Public functions.
//////////////////////////////////////////////////////////////////////////

NTSTATUS
NTAPI
InjInitialize(
    _In_ PDRIVER_OBJECT DriverObject,
    _In_ PUNICODE_STRING RegistryPath,
    _In_ PINJ_SETTINGS Settings
);

VOID NTAPI InjDestroy(VOID);

NTSTATUS
NTAPI
InjCreateInjectionInfo(_In_opt_ PINJ_INJECTION_INFO *InjectionInfo, _In_ HANDLE ProcessId);

VOID NTAPI InjRemoveInjectionInfo(_In_ PINJ_INJECTION_INFO InjectionInfo, _In_ BOOLEAN FreeMemory);

VOID NTAPI InjRemoveInjectionInfoByProcessId(_In_ HANDLE ProcessId, _In_ BOOLEAN FreeMemory);

PINJ_INJECTION_INFO
NTAPI
InjFindInjectionInfo(_In_ HANDLE ProcessId);

BOOLEAN
NTAPI
InjCanInject(_In_ PINJ_INJECTION_INFO InjectionInfo);

NTSTATUS
NTAPI
InjInject(_In_ PINJ_INJECTION_INFO InjectionInfo);

//////////////////////////////////////////////////////////////////////////
// Notify routines.
//////////////////////////////////////////////////////////////////////////

VOID NTAPI InjCreateProcessNotifyRoutineEx(
    _Inout_ PEPROCESS Process,
    _In_ HANDLE ProcessId,
    _Inout_opt_ PPS_CREATE_NOTIFY_INFO CreateInfo
);

VOID NTAPI InjLoadImageNotifyRoutine(
    _In_opt_ PUNICODE_STRING FullImageName,
    _In_ HANDLE ProcessId,
    _In_ PIMAGE_INFO ImageInfo
);

#ifdef __cplusplus
}
#endif
