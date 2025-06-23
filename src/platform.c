#define _GNU_SOURCE
#include <dd/attrs.h>
#include <dd/languages.h>
#include <dd/platform.h>
#include <dd/version.h>

#include <fcntl.h>
#include <limits.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/utsname.h>
#include <unistd.h>

#define LIBC_VERSION_MAX_SIZE 32
#define OS_NAME_MAX_SIZE 32
#define OS_VERSION_MAX_SIZE 32

#define ETC_OS_RELEASE_MAX_SIZE 4096

static const char *OS_RELEASE_FILE = "/etc/os-release";
static const char *MUSL_LIBC = "musl";

typedef struct {
  char hostname[_POSIX_HOST_NAME_MAX];
  char libc_version[LIBC_VERSION_MAX_SIZE];
  bool os_release_read;  // used to lazy read os-release file
  char os_name[OS_NAME_MAX_SIZE];
  char os_version[OS_VERSION_MAX_SIZE];
  struct utsname kernel_infos;
  platform_libc_flavor libc;
  semver_t libc_version_semver;
} platform;

platform plat = {0};

static void set_hostname() {
  if (gethostname(plat.hostname, sizeof(plat.hostname)) != 0) {
    strncpy(plat.hostname, "unknown", sizeof(plat.hostname) - 1);
    plat.hostname[sizeof(plat.hostname) - 1] = '\0';
  }
}

const char *platform_hostname() {
  return plat.hostname;
}

const char *platform_architecture() {
#if defined(__x86_64__)
  return "x86_64";
#elif defined(__aarch64__)
  return "aarch64";
#else
#error "Unsupported architecture: compilation aborted"
  return NULL;
#endif
}

STATIC_UNLESS_TESTS void set_libc_real(const char *libc_version, bool is_glibc) {
  if (is_glibc) {
    plat.libc = LIBC_GLIBC;
    if (strlen(libc_version) > sizeof("glibc ") - 1) {
      semver_from_string(libc_version + sizeof("glibc ") - 1, &plat.libc_version_semver);
    }
    return;
  }

  plat.libc = LIBC_MUSL;
  strncpy(plat.libc_version, MUSL_LIBC, sizeof(plat.libc_version));
}

static void set_libc() {
  size_t size = confstr(_CS_GNU_LIBC_VERSION, plat.libc_version, sizeof(plat.libc_version));
  set_libc_real(plat.libc_version, size > 0);
}

platform_libc_flavor platform_libc() {
  return plat.libc;
}

const char *platform_libc_version() {
  return plat.libc_version;
}

semver_t platform_libc_version_semver() {
  return plat.libc_version_semver;
}

static void set_kernel_infos() {
  uname(&plat.kernel_infos);
}

const char *platform_kernel_name() {
  return plat.kernel_infos.sysname;
}

const char *platform_kernel_release() {
  return plat.kernel_infos.release;
}

const char *platform_kernel_version() {
  return plat.kernel_infos.version;
}

STATIC_UNLESS_TESTS void copy_value_trim_quotes(char *dest, size_t dest_size, const char *src) {
  if (!dest || !src || dest_size == 0) {
    return;
  }

  // Skip leading quotes
  while (*src == '"' || *src == '\'') {
    src++;
  }

  size_t len = strnlen(src, dest_size - 1);
  if (len == 0) {
    dest[0] = '\0';
    return;
  }

  const char *end = src + len - 1;

  // Trim trailing quotes
  while (end > src && (*end == '"' || *end == '\'')) {
    end--;
  }

  len = (size_t)(end - src + 1);
  if (len >= dest_size) {
    len = dest_size - 1;
  }

  memcpy(dest, src, len);
  dest[len] = '\0';
}

STATIC_UNLESS_TESTS void set_os_infos(const char *release_file) {
  plat.os_release_read = true;

  int fd = open(release_file, O_RDONLY);
  if (fd == -1) {
    return;
  }

  char buf[ETC_OS_RELEASE_MAX_SIZE];
  ssize_t len = read(fd, buf, sizeof(buf) - 1);
  close(fd);
  if (len <= 0) {
    return;
  }
  buf[len] = '\0';  // Ensure null-terminated

  char *saveptr = NULL;
  char *line = strtok_r(buf, "\n", &saveptr);
  while (line != NULL) {
#define NAME_KEY "NAME="
#define VERSION_KEY "VERSION="
#define VERSION_ID_KEY "VERSION_ID="

    if (strncmp(line, NAME_KEY, sizeof(NAME_KEY) - 1) == 0) {
      copy_value_trim_quotes(plat.os_name, sizeof(plat.os_name), line + sizeof(NAME_KEY) - 1);
    } else if (strncmp(line, VERSION_KEY, sizeof(VERSION_KEY) - 1) == 0) {
      copy_value_trim_quotes(
          plat.os_version, sizeof(plat.os_version), line + sizeof(VERSION_KEY) - 1
      );
    } else if (strncmp(line, VERSION_ID_KEY, sizeof(VERSION_ID_KEY) - 1) == 0 &&
               plat.os_version[0] == '\0') {
      copy_value_trim_quotes(
          plat.os_version, sizeof(plat.os_version), line + sizeof(VERSION_ID_KEY) - 1
      );
    }

    line = strtok_r(NULL, "\n", &saveptr);
  }
}

const char *platform_os_name() {
  if (!plat.os_release_read) {
    set_os_infos(OS_RELEASE_FILE);
  }
  return plat.os_name;
}

const char *platform_os_version() {
  if (!plat.os_release_read) {
    set_os_infos(OS_RELEASE_FILE);
  }
  return plat.os_version;
}

bool platform_init() {
  memset(&plat, 0, sizeof(plat));
  set_hostname();
  set_libc();
  set_kernel_infos();
  return true;
}
