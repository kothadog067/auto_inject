#define _GNU_SOURCE

#include <fcntl.h>
#include <string.h>
#include <sys/mman.h>
#include <sys/syscall.h>
#include <unistd.h>

#include <dd/attrs.h>
#include <dd/memfd.h>

#ifndef MFD_CLOEXEC
#define MFD_CLOEXEC 0x0001U
#endif

#ifndef MFD_ALLOW_SEALING
#define MFD_ALLOW_SEALING 0x0002U
#endif

#ifndef F_LINUX_SPECIFIC_BASE
#define F_LINUX_SPECIFIC_BASE 1024
#endif

#ifndef F_ADD_SEALS
#define F_ADD_SEALS (F_LINUX_SPECIFIC_BASE + 9)
#endif

#ifndef F_SEAL_SEAL
#define F_SEAL_SEAL 0x0001 /* prevent further seals from being set */
#endif

#ifndef F_SEAL_SHRINK
#define F_SEAL_SHRINK 0x0002 /* prevent file from shrinking */
#endif

#ifndef F_SEAL_GROW
#define F_SEAL_GROW 0x0004 /* prevent file from growing */
#endif

#ifndef F_SEAL_WRITE
#define F_SEAL_WRITE 0x0008 /* prevent writes */
#endif

EXTERN_WEAK int memfd_create(const char *name, unsigned int flags) {
#ifdef __APPLE__
  (void)name;
  (void)flags;
  // memfd_create is not natively supported on Apple platforms; but we could do it ourselves
  // later with something like
  // https://github.com/zchee/go-memfd/blob/795dadfb3610c54ab75142386d009675a2dc5ca4/memfd_darwin.go
  return -1;
#else
  // to support old libc versions that does not implement the memfd_create syscall wrapper
  return (int)(syscall(SYS_memfd_create, name, flags));
#endif
}

int write_data_to_memfd(const char *memfd_file_name, const char *data) {
  int fd = memfd_create(memfd_file_name, MFD_ALLOW_SEALING | MFD_CLOEXEC);
  if (fd < 0) {
    return -1;
  }

  if (write(fd, data, strlen(data)) < 0) {
    close(fd);
    return -1;
  }

  if (fcntl(fd, F_ADD_SEALS, F_SEAL_SHRINK | F_SEAL_GROW | F_SEAL_WRITE) < 0) {
    close(fd);
    return -1;
  }

  return 0;
}
