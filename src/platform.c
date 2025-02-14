#define _GNU_SOURCE
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#include <dd/platform.h>

int is_k8s(void) {
  char *platform = getenv(PLATFORM_ENV_KEY);
  // make sure platform exists, and that it equals to PLATFORM_ENV_K8S_VAL
  return platform &&
         (strncmp(platform, PLATFORM_ENV_K8S_VAL, sizeof(sizeof(PLATFORM_ENV_K8S_VAL) - 1)) == 0);
}

#define MUSL_LIBC "musl"
#define BUF_LIBC_VERSION 32

const char *get_libc_version(void) {
  static char buffer[BUF_LIBC_VERSION];
  if (confstr(_CS_GNU_LIBC_VERSION, buffer, sizeof(buffer)) > 0) {
    return buffer;
  }
  return MUSL_LIBC;
}

int is_musl(void) {
  return strncmp(get_libc_version(), MUSL_LIBC, sizeof(MUSL_LIBC)) == 0;
}