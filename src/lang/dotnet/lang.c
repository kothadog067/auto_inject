// need to add copyright header!
#define _GNU_SOURCE
#ifndef __APPLE__
#include <link.h>
#endif

#include <assert.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <dd/languages.h>

#include "consts.h"
#include "dotnet.h"

#define DL_ITERATE_PHDR_STOP 1
#define DL_ITERATE_PHDR_CONTINUE 0

typedef struct dotnet_signature {
  char signature[sizeof(bundleHeaderPlaceholder)];
  char padding[8];
  char *version;
} dotnet_signature_t;

dotnet_signature_t *dotnet_signature;

#ifndef __APPLE__
static int find_signature_in_buffer(void *buffer, size_t buffer_len) {
  dotnet_signature =
      memmem(buffer, buffer_len, &bundleHeaderPlaceholder, sizeof(bundleHeaderPlaceholder));

  if (dotnet_signature == NULL) {
    dotnet_signature = memmem(buffer, buffer_len, &testVarPlaceholder, sizeof(testVarPlaceholder));
  }
  return dotnet_signature == NULL ? 0 : 1;
}

int sections_cb(
    struct dl_phdr_info *info,
    __attribute__((unused)) size_t size,
    __attribute__((unused)) void *data
) {
  for (size_t i = 0; i < info->dlpi_phnum; i++) {
    // find the a data section (Writable, Readable, NOT eXectuable, and PT_LOAD)
    if (((uintmax_t)info->dlpi_phdr[i].p_flags & (PF_R | PF_W)) != (PF_R | PF_W)) {
      continue;
    }

    if (info->dlpi_phdr[i].p_type != PT_LOAD) {
      continue;
    }

    // we do p_filesz to make sure we dont waste time on parsing bss
    *((int *)data) = find_signature_in_buffer(
        (void *)(info->dlpi_addr + info->dlpi_phdr[i].p_vaddr), info->dlpi_phdr[i].p_filesz
    );
    if (*((int *)data) == 1) {
      return DL_ITERATE_PHDR_STOP;
    }
  }
  return DL_ITERATE_PHDR_STOP;
}
#endif

#ifndef __APPLE__
static int find_signature_in_data_sections() {
  int result = 0;
  dl_iterate_phdr(sections_cb, &result);
  return result;
}
#endif

/**
 * @brief Try to exploit the linker\loader to find a symbol that is
 * 'unique[ish]' to dotnet
 */
inline int dotnet_match() {
#ifndef __APPLE__
  return find_signature_in_data_sections();
#else
  return 0;  // On Apple platforms, we don't have a reliable way to find the signature without
             // additional libraries or tools.
#endif
}

#ifndef __APPLE__
inline int dotnet_get_version(__attribute__((unused)) semver_t *dotnet_version_out) {
  if (!dotnet_version_out) {
    return 0;
  }

  if (!dotnet_signature) {
    INIT_VERSION_TO_ZERO(dotnet_version_out);
    return 0;
  }

  char *dotnet_version_ptr = strchr((char *)&dotnet_signature->version, ' ') + 1;
  if (dotnet_version_ptr == (char *)0x1) {  // we couldn't find "@(#)Version 8.0"
    INIT_VERSION_TO_ZERO(dotnet_version_out);
    return 0;
  }
  int res = parse_semver_string(dotnet_version_ptr, dotnet_version_out);
  return res;
}

int dotnet_get_version_string(char *out, size_t out_max_len) {
  semver_t dotnet_version;

  if (out_max_len < 1 || !out || !dotnet_get_version(&dotnet_version)) {
    return 0;
  }

  return semver_to_string(out, out_max_len, &dotnet_version);
}
#else
inline int dotnet_get_version(__attribute__((unused)) semver_t *dotnet_version_out) {
  if (!dotnet_version_out) {
    return 0;
  }

  INIT_VERSION_TO_ZERO(dotnet_version_out);
  return 0;  // On Apple platforms, we don't have a reliable way to get the version.
}

int dotnet_get_version_string(char *out, size_t out_max_len) {
  semver_t dotnet_version;

  if (out_max_len < 1 || !out || !dotnet_get_version(&dotnet_version)) {
    return 0;
  }

  return semver_to_string(out, out_max_len, &dotnet_version);
}
#endif

language_operations const dotnet_operations = {
    .codename = "dotnet",
    .get_version_semver = dotnet_get_version,
    .get_version_string = dotnet_get_version_string,
    .is_match = dotnet_match
};
