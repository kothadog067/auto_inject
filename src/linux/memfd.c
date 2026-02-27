#define _GNU_SOURCE

#include <fcntl.h>
#include <string.h>
#include <sys/mman.h>
#include <sys/syscall.h>
#include <unistd.h>

#include <dd/attrs.h>
#include <dd/crashtracker.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/memfd.h>
#include <dd/runtime_id.h>
#include <dd/version.h>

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
  // to support old libc versions that does not implement the memfd_create syscall wrapper
  return (int)(syscall(SYS_memfd_create, name, flags));
}

static int write_data_to_memfd(const char *memfd_file_name, const char *data) {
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

void record_memfd_info() {
  DD_STAGE(RECORD_MEMFD_INFO);

  // Legacy memfd file containing only the language name
  if (write_data_to_memfd(MEMFD_LANGUAGE_DETECT_FILENAME, language_name()) < 0) {
    DD_LOG_WARNING("failed to write language to memfd");
  } else {
    DD_LOG_DEBUG("wrote language to memfd file");
  }

  // New memfd file encoded in json
  char lang_ver_str[VERSION_STRING_MAX] = {0};
  const char *lang_ver = language_version();
  if (semver_to_string(lang_ver_str, sizeof(lang_ver_str), language_version_semver())) {
    lang_ver = lang_ver_str;
  }

  char content[256];
  int content_len = snprintf(
      content, sizeof(content),
      "{"
      "\"runtime_id\":\"%s\","
      "\"language_name\":\"%s\""
      ",\"language_version\":\"%s\""
      "}",
      get_runtime_id(), language_name(), lang_ver
  );

  if (content_len < 0 || (size_t)content_len >= sizeof(content)) {
    DD_LOG_DEBUG("failed to format metadata content");
    return;
  }

  if (write_data_to_memfd(MEMFD_METADATA_FILENAME, content) < 0) {
    DD_LOG_DEBUG("failed to write metadata to memfd");
    return;
  }
}
