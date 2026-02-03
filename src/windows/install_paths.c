#include "install_paths.h"

#include <dd/inject.h>
#include <dd/log.h>
#include <dd/strings.h>

#include <windows.h>

#define DLL_DEPTH_FROM_DATADOG_DIR 6

static char datadog_path[MAX_PATH] = {0};
static bool initialized = false;

static bool is_ascii_string(const wchar_t *str) {
  if (!str) {
    return false;
  }
  for (const wchar_t *p = str; *p != L'\0'; p++) {
    if ((*p & 0x80) != 0) {
      return false;
    }
  }
  return true;
}

bool datadog_path_init(HMODULE hModule) {
  if (!hModule) {
    DD_LOG_ERROR("invalid module handle");
    return false;
  }

  wchar_t dll_path_w[MAX_PATH] = {0};

  DWORD result = GetModuleFileNameW(hModule, (LPWSTR)dll_path_w, ARRAY_LENGTH(dll_path_w));
  if (result == 0 || result == ARRAY_LENGTH(dll_path_w)) {
    DD_LOG_ERROR("failed to get DLL path: error %lu", GetLastError());
    return false;
  }

  if (!is_ascii_string(dll_path_w)) {
    DD_LOG_ERROR("DLL path contains non-ASCII characters: %ls", dll_path_w);
    return false;
  }

  char dll_path[MAX_PATH] = {0};
  if (!wchar_to_utf8_buf(dll_path_w, dll_path, sizeof(dll_path))) {
    DD_LOG_ERROR("failed to convert DLL path from wide-char to UTF-8");
    return false;
  }

  for (size_t i = 0; i < DLL_DEPTH_FROM_DATADOG_DIR; i++) {
    char *current_backslash_pos = strrchr(dll_path, '\\');

    if (!current_backslash_pos) {
      DD_LOG_ERROR("dll path does not contain expected depth from Datadog directory");
      return false;
    }

    *current_backslash_pos = '\0';
  }

  if (!strncpy_safer(datadog_path, dll_path, sizeof(datadog_path))) {
    return false;
  }

  initialized = true;
  return true;
}

const char *get_datadog_path(void) {
  return initialized ? datadog_path : NULL;
}
