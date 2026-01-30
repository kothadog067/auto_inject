#define _GNU_SOURCE
#include <string.h>
#include <unistd.h>
#include <errno.h>

// Internal storage for mocked hostname
static char mock_hostname_storage[256] = "localhost";
static int mock_hostname_initialized = 0;

// Mock implementation of sethostname that stores hostname internally
int sethostname(const char *name, size_t len) {
  if (len == 0 || len > sizeof(mock_hostname_storage) - 1) {
    errno = EINVAL;
    return -1;
  }

  // Copy the hostname to internal storage
  size_t copy_len = len < sizeof(mock_hostname_storage) - 1 ? len : sizeof(mock_hostname_storage) - 1;
  memcpy(mock_hostname_storage, name, copy_len);
  mock_hostname_storage[copy_len] = '\0';
  mock_hostname_initialized = 1;

  return 0;
}

// Mock implementation of gethostname that retrieves from internal storage
int gethostname(char *name, size_t len) {
  if (len == 0) {
    errno = EINVAL;
    return -1;
  }

  // Use stored hostname if sethostname was called, otherwise use default
  const char *hostname = mock_hostname_initialized ? mock_hostname_storage : "localhost";
  size_t hostname_len = strlen(hostname);

  if (len < hostname_len + 1) {
    errno = ENAMETOOLONG;
    return -1;
  }

  strncpy(name, hostname, len - 1);
  name[len - 1] = '\0';
  return 0;
}
