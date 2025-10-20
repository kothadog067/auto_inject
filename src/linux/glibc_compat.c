// Note:
// Some functions in this file come from
// https://github.com/DataDog/nginx-datadog/blob/cf1a29a07853f2c89fb36064ae1e4d836d768ebf/build_env/glibc_compat.c
// If you need to add a function here, you should have a look at this file first.

#ifdef __aarch64__
#define _STAT_VER 0
#else
#define _STAT_VER 1
#endif

// glibc before 2.33 (2021) doesn't have these
int stat(const char *restrict path, void *restrict buf) {
  int __xstat(int, const char *restrict, void *restrict);
  return __xstat(_STAT_VER, path, buf);
}

int fstat(int fd, void *buf) {
  int __fxstat(int, int, void *);
  return __fxstat(_STAT_VER, fd, buf);
}

int lstat(const char *restrict path, void *restrict buf) {
  int __lxstat(int, const char *restrict, void *restrict);
  return __lxstat(_STAT_VER, path, buf);
}
