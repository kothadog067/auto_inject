#include "injlib.h"

#include <ntddk.h>
#include <ntimage.h>

#if defined(_M_AMD64) || defined(_M_ARM64)
#define INJ_CONFIG_SUPPORTS_WOW64
#endif

//////////////////////////////////////////////////////////////////////////
// ke.h
//////////////////////////////////////////////////////////////////////////

typedef enum _KAPC_ENVIRONMENT {
  OriginalApcEnvironment,
  AttachedApcEnvironment,
  CurrentApcEnvironment,
  InsertApcEnvironment
} KAPC_ENVIRONMENT;

typedef VOID(NTAPI *PKNORMAL_ROUTINE)(
    _In_ PVOID NormalContext,
    _In_ PVOID SystemArgument1,
    _In_ PVOID SystemArgument2
);

typedef VOID(NTAPI *PKKERNEL_ROUTINE)(
    _In_ PKAPC Apc,
    _Inout_ PKNORMAL_ROUTINE *NormalRoutine,
    _Inout_ PVOID *NormalContext,
    _Inout_ PVOID *SystemArgument1,
    _Inout_ PVOID *SystemArgument2
);

typedef VOID(NTAPI *PKRUNDOWN_ROUTINE)(_In_ PKAPC Apc);

NTKERNELAPI
VOID NTAPI KeInitializeApc(
    _Out_ PRKAPC Apc,
    _In_ PETHREAD Thread,
    _In_ KAPC_ENVIRONMENT Environment,
    _In_ PKKERNEL_ROUTINE KernelRoutine,
    _In_opt_ PKRUNDOWN_ROUTINE RundownRoutine,
    _In_opt_ PKNORMAL_ROUTINE NormalRoutine,
    _In_opt_ KPROCESSOR_MODE ApcMode,
    _In_opt_ PVOID NormalContext
);

NTKERNELAPI
BOOLEAN
NTAPI
KeInsertQueueApc(
    _Inout_ PRKAPC Apc,
    _In_opt_ PVOID SystemArgument1,
    _In_opt_ PVOID SystemArgument2,
    _In_ KPRIORITY Increment
);

NTKERNELAPI
BOOLEAN
NTAPI
KeAlertThread(_Inout_ PKTHREAD Thread, _In_ KPROCESSOR_MODE AlertMode);

NTKERNELAPI
BOOLEAN
NTAPI
KeTestAlertThread(_In_ KPROCESSOR_MODE AlertMode);

//////////////////////////////////////////////////////////////////////////
// ps.h
//////////////////////////////////////////////////////////////////////////

NTKERNELAPI
PVOID
NTAPI
PsGetProcessWow64Process(_In_ PEPROCESS Process);

NTKERNELAPI
PCHAR
NTAPI
PsGetProcessImageFileName(_In_ PEPROCESS Process);

NTKERNELAPI
BOOLEAN
NTAPI
PsIsProtectedProcess(_In_ PEPROCESS Process);

NTKERNELAPI
USHORT
NTAPI
PsWow64GetProcessMachine(_In_ PEPROCESS Process);

//////////////////////////////////////////////////////////////////////////
// ntrtl.h
//////////////////////////////////////////////////////////////////////////

#define RTL_DUPLICATE_UNICODE_STRING_NULL_TERMINATE (0x00000001)
#define RTL_DUPLICATE_UNICODE_STRING_ALLOCATE_NULL_STRING (0x00000002)

NTSYSAPI
NTSTATUS
NTAPI
RtlDuplicateUnicodeString(
    _In_ ULONG Flags,
    _In_ PUNICODE_STRING StringIn,
    _Out_ PUNICODE_STRING StringOut
);

NTSYSAPI
PVOID
NTAPI
RtlImageDirectoryEntryToData(
    _In_ PVOID BaseOfImage,
    _In_ BOOLEAN MappedAsImage,
    _In_ USHORT DirectoryEntry,
    _Out_ PULONG Size
);

//////////////////////////////////////////////////////////////////////////
// Definitions.
//////////////////////////////////////////////////////////////////////////

#define INJ_MEMORY_TAG ' jnI'

//////////////////////////////////////////////////////////////////////////
// Function prototypes.
//////////////////////////////////////////////////////////////////////////

NTSTATUS
NTAPI
InjpQueueApc(
    _In_ KPROCESSOR_MODE ApcMode,
    _In_ PKNORMAL_ROUTINE NormalRoutine,
    _In_ PVOID NormalContext,
    _In_ PVOID SystemArgument1,
    _In_ PVOID SystemArgument2
);

VOID NTAPI InjpInjectApcNormalRoutine(
    _In_ PVOID NormalContext,
    _In_ PVOID SystemArgument1,
    _In_ PVOID SystemArgument2
);

VOID NTAPI InjpInjectApcKernelRoutine(
    _In_ PKAPC Apc,
    _Inout_ PKNORMAL_ROUTINE *NormalRoutine,
    _Inout_ PVOID *NormalContext,
    _Inout_ PVOID *SystemArgument1,
    _Inout_ PVOID *SystemArgument2
);

//////////////////////////////////////////////////////////////////////////
// Private constant variables.
//////////////////////////////////////////////////////////////////////////

ANSI_STRING LdrLoadDllRoutineName = RTL_CONSTANT_STRING("LdrLoadDll");

//
// Paths can have format "\Device\HarddiskVolume3\Windows\System32\ntdll.dll",
// so only the end of the string is compared.
//

UNICODE_STRING InjpSystemDll = RTL_CONSTANT_STRING(L"\\System32\\ntdll.dll");

//
// ;++
// ;
// ; VOID
// ; NTAPI
// ; ApcNormalRoutine(
// ;   _In_ PVOID NormalContext,
// ;   _In_ PVOID SystemArgument1,
// ;   _In_ PVOID SystemArgument2
// ;   )
// ;
// ; Routine Description:
// ;
// ;    This routine loads DLL specified in the NormalContext.
// ;
// ;    If native process is being injected, this function is called
// ;    from the ntdll.dll!KiUserApcDispatcher routine.
// ;
// ;    The shellcode is equivalent to this code - regardless of the
// ;    architecture:
// ;
// ;    VOID
// ;    NTAPI
// ;    ApcNormalRoutine(
// ;        _In_ PVOID NormalContext,    // LdrLoadDll routine address
// ;        _In_ PVOID SystemArgument1,  // DllPath
// ;        _In_ PVOID SystemArgument2   // DllPath length
// ;        )
// ;    {
// ;        UNICODE_STRING DllName;
// ;        PVOID          BaseAddress;
// ;
// ;        DllName.Length        = (USHORT)SystemArgument2;
// ;        DllName.MaximumLength = (USHORT)SystemArgument2;
// ;        DllName.Buffer        = (PWSTR) SystemArgument1;
// ;
// ;        ((PLDRLOADDLL_ROUTINE)NormalContext)(0, 0, &DllName, &BaseAddress);
// ;    }
// ;
// ;    // See: https://gcc.godbolt.org/z/1DDtuW
// ;
// ; Arguments:
// ;
// ;    NormalContext   - LdrLoadDll routine address.
// ;    SystemArgument1 - DLL path.
// ;    SystemArgument2 - Length of DLL path.
// ;
// ; Return Value:
// ;
// ;    None.
// ;
// ;--
//

UCHAR InjpThunkX64[] = {
    //
    0x48, 0x83, 0xec, 0x38,              // sub    rsp,0x38
    0x48, 0x89, 0xc8,                    // mov    rax,rcx
    0x66, 0x44, 0x89, 0x44, 0x24, 0x20,  // mov    [rsp+0x20],r8w
    0x66, 0x44, 0x89, 0x44, 0x24, 0x22,  // mov    [rsp+0x22],r8w
    0x4c, 0x8d, 0x4c, 0x24, 0x40,        // lea    r9,[rsp+0x40]
    0x48, 0x89, 0x54, 0x24, 0x28,        // mov    [rsp+0x28],rdx
    0x4c, 0x8d, 0x44, 0x24, 0x20,        // lea    r8,[rsp+0x20]
    0x31, 0xd2,                          // xor    edx,edx
    0x31, 0xc9,                          // xor    ecx,ecx
    0xff, 0xd0,                          // call   rax
    0x48, 0x83, 0xc4, 0x38,              // add    rsp,0x38
    0xc2, 0x00, 0x00,                    // ret    0x0
};  //

//////////////////////////////////////////////////////////////////////////
// Variables.
//////////////////////////////////////////////////////////////////////////

LIST_ENTRY InjInfoListHead;

UNICODE_STRING InjDllPath;

//////////////////////////////////////////////////////////////////////////
// Helper functions.
//////////////////////////////////////////////////////////////////////////

PVOID
NTAPI
RtlxFindExportedRoutineByName(_In_ PVOID DllBase, _In_ PANSI_STRING ExportName) {
  //
  // RtlFindExportedRoutineByName is not exported by ntoskrnl until Win10.
  // Following code is borrowed from ReactOS.
  //

  PULONG NameTable;
  PUSHORT OrdinalTable;
  PIMAGE_EXPORT_DIRECTORY ExportDirectory;
  LONG Low = 0, Mid = 0, High, Ret;
  USHORT Ordinal;
  PVOID Function;
  ULONG ExportSize;
  PULONG ExportTable;

  //
  // Get the export directory.
  //

  ExportDirectory =
      RtlImageDirectoryEntryToData(DllBase, TRUE, IMAGE_DIRECTORY_ENTRY_EXPORT, &ExportSize);

  if (!ExportDirectory) {
    return NULL;
  }

  //
  // Setup name tables.
  //

  NameTable = (PULONG)((ULONG_PTR)DllBase + ExportDirectory->AddressOfNames);
  OrdinalTable = (PUSHORT)((ULONG_PTR)DllBase + ExportDirectory->AddressOfNameOrdinals);

  //
  // Do a binary search.
  //

  High = ExportDirectory->NumberOfNames - 1;
  while (High >= Low) {
    //
    // Get new middle value.
    //

    Mid = (Low + High) >> 1;

    //
    // Compare name.
    //

    Ret = strcmp(ExportName->Buffer, (PCHAR)DllBase + NameTable[Mid]);
    if (Ret < 0) {
      //
      // Update high.
      //
      High = Mid - 1;
    } else if (Ret > 0) {
      //
      // Update low.
      //
      Low = Mid + 1;
    } else {
      //
      // We got it.
      //
      break;
    }
  }

  //
  // Check if we couldn't find it.
  //

  if (High < Low) {
    return NULL;
  }

  //
  // Otherwise, this is the ordinal.
  //

  Ordinal = OrdinalTable[Mid];

  //
  // Validate the ordinal.
  //

  if (Ordinal >= ExportDirectory->NumberOfFunctions) {
    return NULL;
  }

  //
  // Resolve the address and write it.
  //

  ExportTable = (PULONG)((ULONG_PTR)DllBase + ExportDirectory->AddressOfFunctions);
  Function = (PVOID)((ULONG_PTR)DllBase + ExportTable[Ordinal]);

  //
  // We found it!
  //

  NT_ASSERT(
      (Function < (PVOID)ExportDirectory) ||
      (Function > (PVOID)((ULONG_PTR)ExportDirectory + ExportSize))
  );

  return Function;
}

BOOLEAN
NTAPI
RtlxSuffixUnicodeString(
    _In_ PUNICODE_STRING String1,
    _In_ PUNICODE_STRING String2,
    _In_ BOOLEAN CaseInSensitive
) {
  //
  // RtlSuffixUnicodeString is not exported by ntoskrnl until Win10.
  //

  return String2->Length >= String1->Length &&
         RtlCompareUnicodeStrings(
             String2->Buffer + (String2->Length - String1->Length) / sizeof(WCHAR),
             String1->Length / sizeof(WCHAR), String1->Buffer, String1->Length / sizeof(WCHAR),
             CaseInSensitive
         ) == 0;
}

//////////////////////////////////////////////////////////////////////////
// Private functions.
//////////////////////////////////////////////////////////////////////////

NTSTATUS
NTAPI
InjpQueueApc(
    _In_ KPROCESSOR_MODE ApcMode,
    _In_ PKNORMAL_ROUTINE NormalRoutine,
    _In_ PVOID NormalContext,
    _In_ PVOID SystemArgument1,
    _In_ PVOID SystemArgument2
) {
  //
  // Allocate memory for the KAPC structure.
  //

  PKAPC Apc = ExAllocatePoolWithTag(NonPagedPoolNx, sizeof(KAPC), INJ_MEMORY_TAG);

  if (!Apc) {
    return STATUS_INSUFFICIENT_RESOURCES;
  }

  //
  // Initialize and queue the APC.
  //

  KeInitializeApc(
      Apc,                          // Apc
      PsGetCurrentThread(),         // Thread
      OriginalApcEnvironment,       // Environment
      &InjpInjectApcKernelRoutine,  // KernelRoutine
      NULL,                         // RundownRoutine
      NormalRoutine,                // NormalRoutine
      ApcMode,                      // ApcMode
      NormalContext
  );  // NormalContext

  BOOLEAN Inserted = KeInsertQueueApc(
      Apc,              // Apc
      SystemArgument1,  // SystemArgument1
      SystemArgument2,  // SystemArgument2
      0
  );  // Increment

  if (!Inserted) {
    ExFreePoolWithTag(Apc, INJ_MEMORY_TAG);
    return STATUS_UNSUCCESSFUL;
  }

  return STATUS_SUCCESS;
}

VOID NTAPI InjpInjectApcNormalRoutine(
    _In_ PVOID NormalContext,
    _In_ PVOID SystemArgument1,
    _In_ PVOID SystemArgument2
) {
  UNREFERENCED_PARAMETER(SystemArgument1);
  UNREFERENCED_PARAMETER(SystemArgument2);

  PINJ_INJECTION_INFO InjectionInfo = NormalContext;
  InjInject(InjectionInfo);
}

VOID NTAPI InjpInjectApcKernelRoutine(
    _In_ PKAPC Apc,
    _Inout_ PKNORMAL_ROUTINE *NormalRoutine,
    _Inout_ PVOID *NormalContext,
    _Inout_ PVOID *SystemArgument1,
    _Inout_ PVOID *SystemArgument2
) {
  UNREFERENCED_PARAMETER(NormalRoutine);
  UNREFERENCED_PARAMETER(NormalContext);
  UNREFERENCED_PARAMETER(SystemArgument1);
  UNREFERENCED_PARAMETER(SystemArgument2);

  //
  // Common kernel routine for both user-mode and
  // kernel-mode APCs queued by the InjpQueueApc
  // function.  Just release the memory of the APC
  // structure and return back.
  //

  ExFreePoolWithTag(Apc, INJ_MEMORY_TAG);
}

NTSTATUS
NTAPI
InjpInject(
    _In_ PINJ_INJECTION_INFO InjectionInfo,
    _In_ HANDLE SectionHandle,
    _In_ SIZE_T SectionSize
) {
  NTSTATUS Status;

  //
  // First, map this section with read-write access.
  //

  PVOID SectionMemoryAddress = NULL;
  Status = ZwMapViewOfSection(
      SectionHandle, ZwCurrentProcess(), &SectionMemoryAddress, 0, SectionSize, NULL, &SectionSize,
      ViewUnmap, 0, PAGE_READWRITE
  );

  if (!NT_SUCCESS(Status)) {
    goto Exit;
  }

  //
  // Code of the APC routine (ApcNormalRoutine defined in the
  // "shellcode" above) starts at the SectionMemoryAddress.
  // Copy the shellcode to the allocated memory.
  //

  PVOID ApcRoutineAddress = SectionMemoryAddress;
  RtlCopyMemory(ApcRoutineAddress, InjpThunkX64, sizeof(InjpThunkX64));

  //
  // Fill the data of the ApcContext.
  //

  PWCHAR DllPath = (PWCHAR)((PUCHAR)SectionMemoryAddress + sizeof(InjpThunkX64));
  RtlCopyMemory(DllPath, InjDllPath.Buffer, InjDllPath.Length);

  //
  // Unmap the section and map it again, but now
  // with read-execute (no write) access.
  //

  ZwUnmapViewOfSection(ZwCurrentProcess(), SectionMemoryAddress);

  SectionMemoryAddress = NULL;
  Status = ZwMapViewOfSection(
      SectionHandle, ZwCurrentProcess(), &SectionMemoryAddress, 0, PAGE_SIZE, NULL, &SectionSize,
      ViewUnmap, 0, PAGE_EXECUTE_READ
  );

  if (!NT_SUCCESS(Status)) {
    goto Exit;
  }

  //
  // Reassign remapped address.
  //

  ApcRoutineAddress = SectionMemoryAddress;
  DllPath = (PWCHAR)((PUCHAR)SectionMemoryAddress + sizeof(InjpThunkX64));

  PVOID ApcContext = (PVOID)InjectionInfo->LdrLoadDllRoutineAddress;
  PVOID ApcArgument1 = (PVOID)DllPath;
  PVOID ApcArgument2 = (PVOID)InjDllPath.Length;

  PKNORMAL_ROUTINE ApcRoutine = (PKNORMAL_ROUTINE)(ULONG_PTR)ApcRoutineAddress;

  InjDbgPrint(
      "[injlib]: Queuing UserMode APC (PID: %u, RoutineAdress: %p, DLLPath: '%wZ' )\n",
      (ULONG)(ULONG_PTR)PsGetCurrentProcessId(), ApcContext, &InjDllPath
  );

  Status = InjpQueueApc(UserMode, ApcRoutine, ApcContext, ApcArgument1, ApcArgument2);

  if (!NT_SUCCESS(Status)) {
    //
    // If injection failed for some reason, unmap the section.
    //
    ZwUnmapViewOfSection(ZwCurrentProcess(), SectionMemoryAddress);
  } else {
    InjDbgPrint(
        "[injlib]: Injection successful (PID:%u)\n", (ULONG)(ULONG_PTR)PsGetCurrentProcessId()
    );
  }

Exit:
  return Status;
}

//////////////////////////////////////////////////////////////////////////
// Public functions.
//////////////////////////////////////////////////////////////////////////

NTSTATUS
NTAPI
InjInitialize(
    _In_ PDRIVER_OBJECT DriverObject,
    _In_ PUNICODE_STRING RegistryPath,
    _In_ PINJ_SETTINGS Settings
) {
  NTSTATUS Status;

  //
  // Initialize injection info linked list.
  //

  InitializeListHead(&InjInfoListHead);

  ULONG Flags = RTL_DUPLICATE_UNICODE_STRING_NULL_TERMINATE |
                RTL_DUPLICATE_UNICODE_STRING_ALLOCATE_NULL_STRING;

  Status = RtlDuplicateUnicodeString(Flags, &Settings->DllPath, &InjDllPath);
  if (!NT_SUCCESS(Status)) {
    goto Error;
  }

  InjDbgPrint("[injlib]: Initialize\n");

  return Status;

Error:
  InjDestroy();
  return Status;
}

VOID NTAPI InjDestroy(VOID) {
  //
  // Release memory of all injection-info entries.
  //

  PLIST_ENTRY NextEntry = InjInfoListHead.Flink;

  while (NextEntry != &InjInfoListHead) {
    PINJ_INJECTION_INFO InjectionInfo = CONTAINING_RECORD(NextEntry, INJ_INJECTION_INFO, ListEntry);
    NextEntry = NextEntry->Flink;

    ExFreePoolWithTag(InjectionInfo, INJ_MEMORY_TAG);
  }

  RtlFreeUnicodeString(&InjDllPath);
}

NTSTATUS
NTAPI
InjCreateInjectionInfo(_In_opt_ PINJ_INJECTION_INFO *InjectionInfo, _In_ HANDLE ProcessId) {
  PINJ_INJECTION_INFO CapturedInjectionInfo;

  if (InjectionInfo && *InjectionInfo) {
    CapturedInjectionInfo = *InjectionInfo;
  } else {
    CapturedInjectionInfo =
        ExAllocatePoolWithTag(NonPagedPoolNx, sizeof(INJ_INJECTION_INFO), INJ_MEMORY_TAG);

    if (!CapturedInjectionInfo) {
      return STATUS_INSUFFICIENT_RESOURCES;
    }

    if (InjectionInfo) {
      *InjectionInfo = CapturedInjectionInfo;
    }
  }

  RtlZeroMemory(CapturedInjectionInfo, sizeof(INJ_INJECTION_INFO));

  CapturedInjectionInfo->ProcessId = ProcessId;
  CapturedInjectionInfo->ForceUserApc = TRUE;

  InsertTailList(&InjInfoListHead, &CapturedInjectionInfo->ListEntry);

  return STATUS_SUCCESS;
}

VOID NTAPI InjRemoveInjectionInfo(_In_ PINJ_INJECTION_INFO InjectionInfo, _In_ BOOLEAN FreeMemory) {
  RemoveEntryList(&InjectionInfo->ListEntry);

  if (FreeMemory) {
    ExFreePoolWithTag(InjectionInfo, INJ_MEMORY_TAG);
  }
}

VOID NTAPI InjRemoveInjectionInfoByProcessId(_In_ HANDLE ProcessId, _In_ BOOLEAN FreeMemory) {
  PINJ_INJECTION_INFO InjectionInfo = InjFindInjectionInfo(ProcessId);

  if (InjectionInfo) {
    InjRemoveInjectionInfo(InjectionInfo, FreeMemory);
  }
}

PINJ_INJECTION_INFO
NTAPI
InjFindInjectionInfo(_In_ HANDLE ProcessId) {
  PLIST_ENTRY NextEntry = InjInfoListHead.Flink;

  while (NextEntry != &InjInfoListHead) {
    PINJ_INJECTION_INFO InjectionInfo = CONTAINING_RECORD(NextEntry, INJ_INJECTION_INFO, ListEntry);

    if (InjectionInfo->ProcessId == ProcessId) {
      return InjectionInfo;
    }

    NextEntry = NextEntry->Flink;
  }

  return NULL;
}

BOOLEAN
NTAPI
InjCanInject(_In_ PINJ_INJECTION_INFO InjectionInfo) {
  return InjectionInfo->IsNtdllLoaded;
}

NTSTATUS
NTAPI
InjInject(_In_ PINJ_INJECTION_INFO InjectionInfo) {
  NTSTATUS Status;

  //
  // Create memory space for injection-specific data,
  // such as path to the to-be-injected DLL.  Memory
  // of this section will be eventually mapped to the
  // injected process.
  //
  // Note that this memory is created using sections
  // instead of ZwAllocateVirtualMemory, mainly because
  // function ZwProtectVirtualMemory is not exported
  // by ntoskrnl.exe until Windows 8.1.  In case of
  // sections, the effect of memory protection change
  // is achieved by remaping the section with different
  // protection type.
  //

  OBJECT_ATTRIBUTES ObjectAttributes;
  InitializeObjectAttributes(&ObjectAttributes, NULL, OBJ_KERNEL_HANDLE, NULL, NULL);

  HANDLE SectionHandle;
  SIZE_T SectionSize = PAGE_SIZE;
  LARGE_INTEGER MaximumSize;
  MaximumSize.QuadPart = SectionSize;
  Status = ZwCreateSection(
      &SectionHandle, GENERIC_READ | GENERIC_WRITE, &ObjectAttributes, &MaximumSize,
      PAGE_EXECUTE_READWRITE, SEC_COMMIT, NULL
  );

  if (!NT_SUCCESS(Status)) {
    return Status;
  }

  InjpInject(InjectionInfo, SectionHandle, SectionSize);

  ZwClose(SectionHandle);

  if (NT_SUCCESS(Status) && InjectionInfo->ForceUserApc) {
    //
    // Sets CurrentThread->ApcState.UserApcPending to TRUE.
    // This causes the queued user APC to be triggered immediately
    // on next transition of this thread to the user-mode.
    //

    KeTestAlertThread(UserMode);
  }

  return Status;
}

//////////////////////////////////////////////////////////////////////////
// Notify routines.
//////////////////////////////////////////////////////////////////////////

VOID NTAPI InjCreateProcessNotifyRoutineEx(
    _Inout_ PEPROCESS Process,
    _In_ HANDLE ProcessId,
    _Inout_opt_ PPS_CREATE_NOTIFY_INFO CreateInfo
) {
  UNREFERENCED_PARAMETER(Process);

  if (CreateInfo) {
    InjCreateInjectionInfo(NULL, ProcessId);
  } else {
    InjRemoveInjectionInfoByProcessId(ProcessId, TRUE);
  }
}

VOID NTAPI InjLoadImageNotifyRoutine(
    _In_opt_ PUNICODE_STRING FullImageName,
    _In_ HANDLE ProcessId,
    _In_ PIMAGE_INFO ImageInfo
) {
  //
  // Check if current process is injected.
  //

  PINJ_INJECTION_INFO InjectionInfo = InjFindInjectionInfo(ProcessId);

  if (!InjectionInfo || InjectionInfo->IsInjected) {
    return;
  }

  if (PsGetProcessWow64Process(PsGetCurrentProcess())) {
    InjDbgPrint(
        "[injlib]: Ignoring Wow64 (PID: %u, Name: '%s')\n", (ULONG)(ULONG_PTR)ProcessId,
        PsGetProcessImageFileName(PsGetCurrentProcess())
    );

    InjRemoveInjectionInfoByProcessId(ProcessId, TRUE);
    return;
  }

  if (PsIsProtectedProcess(PsGetCurrentProcess())) {
    //
    // Protected processes throw code-integrity error when
    // they are injected.  Signing policy can be changed, but
    // it requires hacking with lots of internal and Windows-
    // version-specific structures.  Simply don't inject such
    // processes.
    //
    // See Blackbone project (https://github.com/DarthTon/Blackbone)
    // if you're interested how protection can be temporarily
    // disabled on such processes.  (Look for BBSetProtection).
    //

    InjDbgPrint(
        "[injlib]: Ignoring protected process (PID: %u, Name: '%s')\n", (ULONG)(ULONG_PTR)ProcessId,
        PsGetProcessImageFileName(PsGetCurrentProcess())
    );

    InjRemoveInjectionInfoByProcessId(ProcessId, TRUE);

    return;
  }

  if (!InjCanInject(InjectionInfo)) {
    //
    // This process is in early stage - important DLLs (such as
    // ntdll.dll - or wow64.dll in case of Wow64 process) aren't
    // properly initialized yet.  We can't inject the DLL until
    // they are.
    //
    // Check if any of the system DLLs we're interested in is being
    // currently loaded - if so, mark that information down into the
    // LoadedDlls field.
    //

    if (RtlxSuffixUnicodeString(&InjpSystemDll, FullImageName, TRUE)) {
      PVOID LdrLoadDllRoutineAddress =
          RtlxFindExportedRoutineByName(ImageInfo->ImageBase, &LdrLoadDllRoutineName);
      InjectionInfo->LdrLoadDllRoutineAddress = LdrLoadDllRoutineAddress;
      InjectionInfo->IsNtdllLoaded = TRUE;
    }

  } else {
    //
    // All necessary DLLs are loaded - perform the injection.
    //
    // Note that injection is done via kernel-mode APC, because
    // InjInject calls ZwMapViewOfSection and MapViewOfSection
    // might be already on the callstack.  Because MapViewOfSection
    // locks the EPROCESS->AddressCreationLock, we would be risking
    // deadlock by calling InjInject directly.
    //

    InjDbgPrint(
        "[injlib]: Queuing KernelMode APC (PID: %u, Wow64: %s, Name: '%s')\n",
        (ULONG)(ULONG_PTR)ProcessId,
        PsGetProcessWow64Process(PsGetCurrentProcess()) ? "TRUE" : "FALSE",
        PsGetProcessImageFileName(PsGetCurrentProcess())
    );

    NTSTATUS Status;
    Status = InjpQueueApc(KernelMode, &InjpInjectApcNormalRoutine, InjectionInfo, NULL, NULL);
    if (!NT_SUCCESS(Status)) {
      InjDbgPrint(
          "[injlib]: Injection failed to queue kernel mode APC (PID: %u)\n",
          (ULONG)(ULONG_PTR)ProcessId
      );
    }

    //
    // Mark that this process is injected.
    //
    InjectionInfo->IsInjected = TRUE;
  }
}
