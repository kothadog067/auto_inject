#define WIN32_LEAN_AND_MEAN
#include <windows.h>

#include <dd/configuration.h>
#include <dd/http_client.h>
#include <dd/log.h>
#include <detours.h>
#include <winsock2.h>

#include "dotnet.h"
#include "java.h"

static HMODULE (*TrueLoadLibraryA)(LPCSTR lib) = LoadLibraryA;

HMODULE MyLoadLibraryA(LPCSTR lpLibFileName) {
  DD_LOG_INFO("[HOOK] Loading %s", lpLibFileName);
  return TrueLoadLibraryA(lpLibFileName);
}

typedef VOID(NTAPI *RtlUserThreadStart_t)(PTHREAD_START_ROUTINE StartAddress, PVOID Parameter);

RtlUserThreadStart_t pOriginalRtlUserThreadStart = NULL;

HANDLE hThread = NULL;

void callDir() {
  STARTUPINFO si;
  PROCESS_INFORMATION pi;
  BOOL result;
  char command[] = "cmd.exe /C dir .";  // "/C" tells cmd.exe to run the command and exit

  ZeroMemory(&si, sizeof(si));
  si.cb = sizeof(si);
  ZeroMemory(&pi, sizeof(pi));

  // Create the process
  result = CreateProcess(
      NULL,     // Application name (NULL means use command line)
      command,  // Command line
      NULL,     // Process security attributes
      NULL,     // Thread security attributes
      FALSE,    // Inherit handles
      0,        // Creation flags
      NULL,     // Use parent's environment
      NULL,     // Use parent's current directory
      &si,      // Pointer to STARTUPINFO
      &pi       // Pointer to PROCESS_INFORMATION
  );

  if (!result) {
    printf("CreateProcess failed (%lu).\n", GetLastError());
    return;
  }

  // Wait until the process finishes
  WaitForSingleObject(pi.hProcess, INFINITE);

  // Close process and thread handles
  CloseHandle(pi.hProcess);
  CloseHandle(pi.hThread);
}

void sendreq() {
  WSADATA wsa;
  SOCKET sock;
  struct sockaddr_in server;
  char request[] = "GET / HTTP/1.1\r\nHost: localhost:8080\r\nConnection: close\r\n\r\n";
  char response[4096];
  int bytes;

  // Initialize Winsock
  if (WSAStartup(MAKEWORD(2, 2), &wsa) != 0) {
    printf("Failed. Error Code: %d\n", WSAGetLastError());
    return;
  }

  // Create socket
  sock = socket(AF_INET, SOCK_STREAM, 0);
  if (sock == INVALID_SOCKET) {
    printf("Could not create socket: %d\n", WSAGetLastError());
    WSACleanup();
    return;
  }

  // Setup sockaddr_in
  server.sin_addr.s_addr = inet_addr("127.0.0.1");
  server.sin_family = AF_INET;
  server.sin_port = htons(8080);

  // Connect to server
  if (connect(sock, (struct sockaddr *)&server, sizeof(server)) < 0) {
    printf("Connection failed.\n");
    closesocket(sock);
    WSACleanup();
    return;
  }

  // Send the request
  if (send(sock, request, strlen(request), 0) < 0) {
    printf("Send failed.\n");
    closesocket(sock);
    WSACleanup();
    return;
  }

  printf("Request sent:\n%s\n", request);

  // Receive and print response
  printf("\nResponse:\n");
  while ((bytes = recv(sock, response, sizeof(response) - 1, 0)) > 0) {
    response[bytes] = '\0';
    printf("%s", response);
  }

  // Cleanup
  closesocket(sock);
  WSACleanup();
}

static DWORD f(LPVOID p) {
  (void)p;
  DD_LOG_INFO("[NEW THREAD] YAY!");
  char hostname[MAX_COMPUTERNAME_LENGTH + 1];
  DWORD n = sizeof(hostname) / sizeof(hostname[0]);
  if (0 == GetComputerNameA(hostname, &n)) {
    hostname[0] = '\0';
  }
  DD_LOG_INFO("[HOOK|RTLUSER] Hostname: %s", hostname);
  dd_http_client *client = http_client_new("http://localhost:8080", 100, 100);
  DD_LOG_INFO("[DMEH] creating HTTP client");
  dd_http_client_request req = {
      .path = "/",
      .method = "GET",
      .content = "",
      .conten_len = 0,
      NULL,
  };

  dd_http_client_response resp;
  DD_LOG_INFO("[DMEH] sending HTTP request");
  result res = http_client_send(client, &req, &resp);
  http_client_release(client);

  if (res.msg) {
    DD_LOG_INFO("[DMEH] result = %s", res.msg);
  }

  return 0;
}

VOID NTAPI HookedRtlUserThreadStart(PTHREAD_START_ROUTINE StartAddress, PVOID Parameter) {
  DD_LOG_INFO("[HOOK|RTLUSER] Loading %p", StartAddress);

  sendreq();
  /*callDir();*/
  /*f(NULL);*/
  /*hThread = CreateThread(NULL, 0, &f, NULL, 0, NULL);*/
  pOriginalRtlUserThreadStart(StartAddress, Parameter);
}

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
  if (DetourIsHelperProcess()) {
    return TRUE;
  }

  switch (FdwReason) {
    case DLL_PROCESS_ATTACH:
      HMODULE hNtdll = GetModuleHandleA("ntdll.dll");
      pOriginalRtlUserThreadStart =
          (RtlUserThreadStart_t)GetProcAddress(hNtdll, "RtlUserThreadStart");
      DetourRestoreAfterWith();

      DetourTransactionBegin();
      DetourUpdateThread(GetCurrentThread());
      DetourAttach(&(PVOID)TrueLoadLibraryA, MyLoadLibraryA);
      DetourAttach(&(PVOID)pOriginalRtlUserThreadStart, HookedRtlUserThreadStart);
      DetourTransactionCommit();
      // Process is attaching to the DLL
      DD_LOG_INFO("DllMain: DLL_PROCESS_ATTACH");
      config_init();
      instrument_java();
      instrument_dotnet();
      break;

    case DLL_THREAD_ATTACH:
    case DLL_THREAD_DETACH:
    case DLL_PROCESS_DETACH:
      DetourTransactionBegin();
      DetourUpdateThread(GetCurrentThread());
      DetourDetach(&(PVOID)TrueLoadLibraryA, MyLoadLibraryA);
      DetourDetach(&(PVOID)pOriginalRtlUserThreadStart, HookedRtlUserThreadStart);
      DetourTransactionCommit();
      break;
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
