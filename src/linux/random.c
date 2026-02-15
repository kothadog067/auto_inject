#define _GNU_SOURCE
#include <errno.h>
#include <fcntl.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/random.h>
#include <sys/syscall.h>
#include <unistd.h>

#include <dd/glibc_compat.h>
#include <dd/log.h>

// getrandom() wrapper added in glibc 2.25 (released in 2017),
// but we must support glibc 2.17+ (Red Hat/CentOS 7).
// SYS_getrandom syscall introduced in Linux 3.17 (2014).
ssize_t _getrandom(void *buf, size_t buflen, unsigned int flags) {
  return TEMP_FAILURE_RETRY(syscall(SYS_getrandom, buf, buflen, flags));
}

ssize_t _urandom(uint8_t *buf, size_t buflen) {
  int fd = open("/dev/urandom", O_RDONLY | O_CLOEXEC);
  if (fd == -1) {
    return -1;
  }

  // Although read() may return fewer bytes than requested, /dev/urandom guarantees that reads of
  // up to 256 bytes will always return the full amount.
  // See https://man7.org/linux/man-pages/man4/urandom.4.html
  ssize_t res = read(fd, buf, buflen);
  close(fd);
  return res;
}

bool dd_random_bytes(uint8_t *buffer, size_t len) {
  // For details about random bytes generation, see:
  // https://github.com/systemd/systemd/blob/e06b9a1d5265d30061a431cadbdcfce9292c2e15/docs/RANDOM_SEEDS.md
  //
  // Try random sources in order:
  // 1. getrandom()
  // 2. /dev/urandom
  if (_getrandom(buffer, len, GRND_NONBLOCK) == (ssize_t)len) {
    DD_LOG_DEBUG("uuid generated using getrandom()");
  } else if (_urandom(buffer, len) == (ssize_t)len) {
    DD_LOG_DEBUG("uuid generated using /dev/urandom");
  } else {
    DD_LOG_DEBUG("cannot generate uuid using getrandom() or /dev/urandom");
    return false;
  }

  return true;
}
