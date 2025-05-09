#include <dd/platform.h>

#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#include <limits.h>

typedef struct {
  char hostname[_POSIX_HOST_NAME_MAX];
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

bool platform_init() {
  set_hostname();
  return true;
}