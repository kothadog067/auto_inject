#define _GNU_SOURCE
#include <errno.h>
#include <fcntl.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/random.h>
#include <sys/syscall.h>
#include <unistd.h>

#include <dd/log.h>

// glibc macro not available in musl
#ifndef TEMP_FAILURE_RETRY
#define TEMP_FAILURE_RETRY(expression)                                                             \
  (__extension__({                                                                                 \
    long int __result;                                                                             \
    do                                                                                             \
      __result = (long int)(expression);                                                           \
    while (__result == -1L && errno == EINTR);                                                     \
    __result;                                                                                      \
  }))
#endif

// getrandom() wrapper added in glibc 2.25 (released in 2017),
// but we must support glibc 2.17+ (Red Hat/CentOS 7).
// SYS_getrandom syscall introduced in Linux 3.17 (2014).
ssize_t _getrandom(void *buf, size_t buflen, unsigned int flags) {
  return TEMP_FAILURE_RETRY(syscall(SYS_getrandom, buf, buflen, flags));
}

ssize_t _urandom(uint8_t *buf, size_t buflen) {
  int fd;

  fd = open("/dev/urandom", O_RDONLY | O_CLOEXEC);
  if (fd == -1) {
    return -1;
  }

  // Although read() may return fewer bytes than requested, /dev/urandom guarantees that reads of
  // up to 256 bytes will always return the full amount.
  // See https://man7.org/linux/man-pages/man4/urandom.4.html
  return read(fd, buf, buflen);
}

bool generate_uuid(char uuid[37]) {
  // For details about random bytes generation, see:
  // https://github.com/systemd/systemd/blob/e06b9a1d5265d30061a431cadbdcfce9292c2e15/docs/RANDOM_SEEDS.md
  uint8_t random_bytes[16] = {0};

  // Try random sources in order:
  // 1. getrandom()
  // 2. /dev/urandom
  if (_getrandom(&random_bytes, sizeof(random_bytes), GRND_NONBLOCK) == sizeof(random_bytes)) {
    DD_LOG_DEBUG("uuid generated using getrandom()");
  } else if (_urandom(random_bytes, sizeof(random_bytes)) == sizeof(random_bytes)) {
    DD_LOG_DEBUG("uuid generated using /dev/urandom");
  } else {
    DD_LOG_DEBUG("cannot generate uuid using getrandom() or /dev/urandom");
    return false;
  }

  random_bytes[6] = (uint8_t)((random_bytes[6] & 0x0F) | 0x40);  // version 4
  random_bytes[8] = (uint8_t)((random_bytes[8] & 0x3F) | 0x80);  // variant RFC 4122

  snprintf(
      uuid, 37, "%02x%02x%02x%02x-%02x%02x-%02x%02x-%02x%02x-%02x%02x%02x%02x%02x%02x",
      random_bytes[0], random_bytes[1], random_bytes[2], random_bytes[3], random_bytes[4],
      random_bytes[5], random_bytes[6], random_bytes[7], random_bytes[8], random_bytes[9],
      random_bytes[10], random_bytes[11], random_bytes[12], random_bytes[13], random_bytes[14],
      random_bytes[15]
  );

  return true;
}
