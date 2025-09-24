#include <stdio.h>
#include <strsafe.h>
#include <windows.h>

#include <detours.h>

void print_usage(const char *prog) {
  printf(
      "Start a process with a DLL.\n"
      "Usage: %s [dll] [command line]",
      prog
  );
}

int start_process_with_dll(const char *exe, char *cmdline, char *dll) {
  STARTUPINFOA si;
  PROCESS_INFORMATION pi;

  ZeroMemory(&si, sizeof(si));
  ZeroMemory(&pi, sizeof(pi));
  si.cb = sizeof(si);

  if (exe[0] == 0) {
    printf("Starting: `%s`\n", cmdline);
  } else {
    if (cmdline[0] == 0) {
      printf("Starting: `%s`\n", exe);
    } else {
      printf("Starting: `%s %s`\n", exe, cmdline);
    }
  }
  printf("    with: `%s`\n", dll);

  const char *dlls[] = {dll};
  if (!DetourCreateProcessWithDllsA(
          exe[0] ? exe : NULL, cmdline, NULL, NULL, TRUE,
          CREATE_DEFAULT_ERROR_MODE | CREATE_SUSPENDED, NULL, NULL, &si, &pi, 1, dlls, NULL
      )) {
    return GetLastError();
  }

  ResumeThread(pi.hThread);
  WaitForSingleObject(pi.hProcess, INFINITE);

  DWORD dwResult = 0;
  if (!GetExitCodeProcess(pi.hProcess, &dwResult)) {
    return GetLastError();
  }

  return 0;
}

int main(int argc, char *argv[]) {
  if (argc < 3) {
    print_usage(argv[0]);
    return 1;
  }

  char dll_path[MAX_PATH];
  char *filepath = NULL;
  // TODO: Fix `GetFullPathName`
  if (GetFullPathName(argv[1], MAX_PATH, dll_path, &filepath) == 0) {
    fprintf(stderr, "Error: %s is not a valid dll path: %ld\n", argv[1], GetLastError());
    return 2;
  }

  HMODULE hDll = LoadLibraryExA(dll_path, NULL, DONT_RESOLVE_DLL_REFERENCES);
  if (hDll == NULL) {
    fprintf(stderr, "Error: %s failed to load (%ld)", dll_path, GetLastError());
    return 3;
  }

  char exe[MAX_PATH];
  char exe_absolute[MAX_PATH];
  char *p = NULL;
  SearchPathA(NULL, exe, ".exe", MAX_PATH, exe_absolute, &p);

  char cmdline[MAX_PATH];
  cmdline[0] = '\0';

  StringCchCopyA(exe, sizeof(exe), argv[2]);
  for (int i = 3; i < argc; ++i) {
    if (strchr(argv[i], ' ') != NULL || strchr(argv[i], '\t') != NULL) {
      StringCchCatA(cmdline, sizeof(cmdline), "\"");
      StringCchCatA(cmdline, sizeof(cmdline), argv[i]);
      StringCchCatA(cmdline, sizeof(cmdline), "\"");
    } else {
      StringCchCatA(cmdline, sizeof(cmdline), argv[i]);
    }

    if (i + 1 < argc) {
      StringCchCatA(cmdline, sizeof(cmdline), " ");
    }
  }

  int rc = start_process_with_dll(exe_absolute, cmdline, dll_path);
  if (rc != 0) {
    fprintf(stderr, "Error: failed %d\n", rc);
  }

  return rc;
}
