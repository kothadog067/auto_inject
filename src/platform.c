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
#include <sys/sysinfo.h>
#include <sys/utsname.h>
#include <time.h>
#include <unistd.h>

#define LIBC_VERSION_MAX_SIZE 32
#define OS_NAME_MAX_SIZE 32
#define OS_VERSION_MAX_SIZE 32
#define COMMAND_LINE_MAX_SIZE 2048

#define ETC_OS_RELEASE_MAX_SIZE 4096

static const char *OS_RELEASE_FILE = "/etc/os-release";
static const char *PROC_STAT_FILE = "/proc/self/stat";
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
  char command_line[COMMAND_LINE_MAX_SIZE];  // command line of the process
  int64_t create_time_millis;                // process creation time in milliseconds since epoch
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

const char *platform_command_line() {
  return plat.command_line;
}

static void set_command_line() {
  // Read the command line from /proc/self/cmdline, which is null-separated.
  // Replace null characters with spaces to make it more readable.
  int fd = open("/proc/self/cmdline", O_RDONLY);
  if (fd < 0) {
    plat.command_line[0] = '\0';  // Fallback to empty string on error
    return;
  }
  ssize_t len = read(fd, plat.command_line, sizeof(plat.command_line) - 1);
  close(fd);
  if (len <= 0) {
    plat.command_line[0] = '\0';  // Fallback to empty string on error
    return;
  }
  // Replace null bytes with spaces, except the last one
  for (ssize_t i = 0; i < len - 1; ++i) {
    if (plat.command_line[i] == '\0') {
      plat.command_line[i] = ' ';
    }
  }
  plat.command_line[len] = '\0';  // Ensure null-terminated
}

int64_t platform_create_time_millis() {
  return plat.create_time_millis;
}

static void set_create_time_millis() {
  // Open /proc/self/stat for reading
  FILE *fp = fopen(PROC_STAT_FILE, "r");
  if (!fp) {
    return;
  }

  // Read the first line into a buffer
  char buf[4096];
  char *result = fgets(buf, sizeof(buf), fp);
  fclose(fp);
  if (!result) {
    return;
  }

  // Find the end of the process name (last closing parenthesis)
  char *end = strrchr(buf, ')');
  if (!end) {
    return;
  }
  end++;

  // Parse from here to find the 20 fields until the 22nd
  char *ptr = end;
  for (int i = 3; i < 22; ++i) {
    ptr = strchr(ptr, ' ');
    if (!ptr) {
      return;
    }
    ptr++;
  }

  // Read the 22nd field, which is the start time in ticks and convert it to milliseconds
  int64_t starttime_ticks;
  sscanf(ptr, "%lld", &starttime_ticks);
  long ticks_per_sec = sysconf(_SC_CLK_TCK);
  int64_t starttime_ms = starttime_ticks * 1000LL / ticks_per_sec;

  // Get system uptime
  struct sysinfo info;
  if (sysinfo(&info) != 0) {
    return;
  }
  int64_t uptime_ms = (long long)info.uptime * 1000;

  // Get current time in milliseconds
  struct timespec now;
  clock_gettime(CLOCK_REALTIME, &now);
  int64_t current_time_ms = now.tv_sec * 1000LL + now.tv_nsec / 1000000;

  // Calculate boot time
  int64_t boot_time_ms = current_time_ms - uptime_ms;

  // Calculate the process creation time in milliseconds since epoch.
  int64_t create_time_ms = boot_time_ms + starttime_ms;

  plat.create_time_millis = create_time_ms;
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
  set_command_line();
  set_create_time_millis();
  return true;
}
