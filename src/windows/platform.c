
#include "dd/platform.h"
#include "dd/log.h"
#include "dd/version.h"
#include "dd/workload_selection.h"

#include <windows.h>
#include <winnt.h>

#ifndef NTSTATUS
#define NTSTATUS LONG
#endif

typedef struct {
  char hostname[MAX_COMPUTERNAME_LENGTH + 1];
  char kernel_name[128];
  char kernel_release[128];
  char kernel_version[128];
  char *os_name;
  char *os_version;
  platform_libc_flavor libc;
  semver_t libc_version;
} platform_info;

static platform_info platform = {0};

static void get_windows_os_info(void) {
  // NOTE(@dmehala): Retrieving the Windows version has been complicated since
  // Windows 8.1. The `GetVersion` function and its variants depend on the
  // application manifest, which is the lowest version supported by the
  // application. Use `RtlGetVersion` to obtain the accurate OS version
  // regardless of the manifest.
  typedef NTSTATUS(WINAPI * RtlGetVersionPtr)(LPOSVERSIONINFOEXW lpVersionInformation);

  RtlGetVersionPtr RtlGetVersion =
      (RtlGetVersionPtr)(void *)GetProcAddress(GetModuleHandleA("ntdll"), "RtlGetVersion");

  if (RtlGetVersion == NULL) {
    platform.os_name = "";
    platform.os_version = "";
    return;
  }

  OSVERSIONINFOEXW os_info;
  ZeroMemory(&os_info, sizeof(OSVERSIONINFOEX));
  os_info.dwOSVersionInfoSize = sizeof(os_info);

  if (RtlGetVersion(&os_info) != 0) {
    platform.os_name = "";
    platform.os_version = "";
    return;
  }

  switch (os_info.dwMajorVersion) {
    case 5: {
      switch (os_info.dwMinorVersion) {
        case 0:
          platform.os_name = "Windows 2000";
          platform.os_version = "NT 5.0";
          break;
        case 1:
          platform.os_name = "Windows XP";
          platform.os_version = "NT 5.1";
          break;
        case 2:
          platform.os_name = "Windows XP";
          platform.os_version = "NT 5.2";
          break;
        default:
          platform.os_name = "Windows XP";
          platform.os_version = "NT 5.x";
          break;
      }
    } break;
    case 6: {
      switch (os_info.dwMinorVersion) {
        case 0:
          platform.os_name = "Windows Vista";
          platform.os_version = "NT 6.0";
          break;
        case 1:
          platform.os_name = "Windows 7";
          platform.os_version = "NT 6.1";
          break;
        case 2:
          platform.os_name = "Windows 8";
          platform.os_version = "NT 6.2";
          break;
        case 3:
          platform.os_name = "Windows 8.1";
          platform.os_version = "NT 6.3";
          break;
        default:
          platform.os_name = "Windows 8.1";
          platform.os_version = "NT 6.x";
          break;
      }
    } break;
    case 10: {
      if (os_info.dwBuildNumber >= 10240 && os_info.dwBuildNumber < 22000) {
        platform.os_name = "Windows 10";
        platform.os_version = "NT 10.0";
        break;
      } else if (os_info.dwBuildNumber >= 22000) {
        platform.os_name = "Windows 11";
        platform.os_version = "NT 21";
        break;
      }
    } break;
    default: {
      platform.os_name = "Windows";
      platform.os_version = "NT";
    }
  }
}

static void get_hostname(void) {
  DWORD n = sizeof(platform.hostname) / sizeof(platform.hostname[0]);
  if (0 == GetComputerNameA(platform.hostname, &n)) {
    platform.hostname[0] = '\0';
  }
}

static void detect_crt_runtime(void) {
  semver_t unknown = {0, 0, 0};
  platform.libc = LIBC_UNKNOWN;
  platform.libc_version = unknown;

  if (GetModuleHandleA("ucrtbase.dll") || GetModuleHandleA("ucrtbased.dll")) {
    platform.libc = LIBC_UCRT;
    return;
  }

  if (GetModuleHandleA("msvcrt.dll") || GetModuleHandleA("msvcr120.dll") ||
      GetModuleHandleA("msvcr110.dll") || GetModuleHandleA("msvcr100.dll") ||
      GetModuleHandleA("msvcr90.dll") || GetModuleHandleA("msvcr80.dll")) {
    platform.libc = LIBC_MSVCRT;
    return;
  }
}

const char *platform_kernel_name(void) {
  return "Windows NT";
}

platform_os_type platform_kernel(void) {
  return PLATFORM_WINDOWS;
}

const char *platform_kernel_release(void) {
  // NOTE(@dmehala): there is no function reliably retrive the kernel name and version.
  // With delay-load use `GetFileVersionInfo` on `ntoskrnl.exe`.
  return "unknown";
}

const char *platform_kernel_version(void) {
  // NOTE(@dmehala): there is no function reliably retrive the kernel name and version.
  // With delay-load use `GetFileVersionInfo` on `ntoskrnl.exe`.
  return "unknown";
}

platform_libc_flavor platform_libc(void) {
  return platform.libc;
}

const char *platform_libc_version(void) {
  return "unknown";
}

semver_t platform_libc_version_semver(void) {
  return platform.libc_version;
}

const char *platform_architecture_str(void) {
#if defined(__aarch64__) || defined(_M_ARM64)
  return "aarch64";
#elif defined(__x86_64__) || defined(_M_X64)
  return "x86_64";
#elif defined(__i386__) || defined(_M_IX86)
  return "x86";
#else
#error "Unsupported architecture: compilation aborted"
#endif
}

platform_architecture_type platform_architecture(void) {
#if defined(__aarch64__) || defined(_M_ARM64)
  return ARCH_AARCH64
#elif defined(__x86_64__) || defined(_M_X64)
  return ARCH_X86_64;
#elif defined(__i386__) || defined(_M_IX86)
  return ARCH_X86;
#else
#error "Unsupported architecture: compilation aborted"
#endif
}

const char *platform_os_name(void) {
  return platform.os_name;
}

const char *platform_os_version(void) {
  return platform.os_version;
}

const char *platform_hostname(void) {
  return platform.hostname;
}

static void update_policies(void) {
  wls_set_hostname(platform_hostname());
  wls_set_process_libc_flavor(platform_libc_flavor_str(platform_libc()));
  /*wls_set_process_libc_version(platform_libc_version());*/
  wls_set_os_distro_version(platform_os_version());
  /*wls_set_os_distro_name(platform_os_name());*/
  /*wls_set_os_kernel_version(platform_kernel_version());*/
  wls_set_os_kernel_name(platform_kernel_name());
  wls_set_os("windows");
}

bool platform_init(const char *release_file) {
  (void)release_file;
  get_windows_os_info();
  get_hostname();
  detect_crt_runtime();
  update_policies();
  return true;
}
