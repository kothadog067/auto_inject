#include <Windows.h>
#include <winternl.h>

#pragma comment(lib, "ntdll")

void OutputDebugString_Nt(const wchar_t *message) {
  /*
  UNICODE_STRING uMessage;
  RtlInitUnicodeString(&uMessage, message);

  PROCESS_BASIC_INFORMATION pbi;
  ULONG ReturnLength;

  NTSTATUS status = NtQueryInformationProcess(
      GetCurrentProcess(),
      ProcessBasicInformation,  // 0x00 - Gets PEB and Process ID
      &pbi, sizeof(pbi), &ReturnLength
  );

  DEBUG_EVENT event = {0};
  event.dwDebugEventCode = OUTPUT_DEBUG_STRING_EVENT;
  event.dwProcessId = pbi.UniqueProcessId;
  event.u.DebugString.lpDebugStringData = message;
  event.u.DebugString.fUnicode = TRUE;
  event.u.DebugString.nDebugStringLength = uMessage.Length;

  NtTraceEvent()
  */
  OutputDebugStringW(message);
}
