#pragma once

// Note:
// Some functions in this file come from
// https://github.com/DataDog/nginx-datadog/blob/cf1a29a07853f2c89fb36064ae1e4d836d768ebf/build_env/glibc_compat.c
// If you need to add a function here, you should have a look at this file first.

#include <math.h>
#include <sys/stat.h>
#include <sys/statfs.h>

#ifdef __cplusplus
extern "C" {
int fstat(int fd, struct stat *buf);
int sigsetjmp(jmp_buf env, int savemask);
}
#else
#endif

int fstat(int fd, struct stat *buf) {
  return fstatfs(fd, (struct statfs *)buf);
}

// introduced in glibc 2.25
void explicit_bzero(void *s, size_t n) {
  volatile unsigned char *p = s;
  while (n--)
    *p++ = 0;
}

// introduced in glibc 2.25
ssize_t getrandom(void *buf, size_t buflen, unsigned int flags) {
  (void)flags;

  // SYS_getrandom is 318 (amd64) or 278 (aarch64)
  // This was only added in Linux 3.17 (2014), so don't use it
  // return syscall(SYS_getrandom, buf, buflen, flags);
  int fd;
  size_t bytes_read = 0;

  fd = open("/dev/urandom", O_RDONLY);
  if (fd < 0) {
    return -1;
  }

  while (bytes_read < buflen) {
    ssize_t result = read(fd, (char *)buf + bytes_read, buflen - bytes_read);
    if (result < 0) {
      if (errno == EINTR) {
        continue;
      }
      close(fd);
      return -1;
    }
    bytes_read += (size_t)result;
  }

  close(fd);
  return (ssize_t)bytes_read;
}

// Math functions required by Lua
// On musl, these functions are included the libc
// But on glibc, these functions are included in the math library

double floor(double x) {
  long l = (long)x;
  return (x < 0 && (double)l != x) ? (double)(l - 1) : (double)l;
}

double fmod(double x, double y) {
  if (y == 0.0)
    return 0.0;
  long qi = (long)(x / y);
  return x - ((double)qi * y);
}

double pow(double base, double exp) {
  if (exp == 0.0)
    return 1.0;
  if (exp == 1.0)
    return base;

  // only support integer exponents for now
  long n = (long)exp;
  if ((double)n != exp) {
    return 1.0;  // fallback for non-integer: unsupported
  }

  double result = 1.0;
  int negative = 0;

  if (n < 0) {
    negative = 1;
    n = -n;
  }

  for (long i = 0; i < n; i++) {
    result *= base;
  }

  return negative ? (1.0 / result) : result;
}
