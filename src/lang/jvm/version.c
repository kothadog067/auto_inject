#define _GNU_SOURCE
#include <ctype.h>
#include <link.h>
#include <string.h>

#include <dd/log.h>
#include <dd/version.h>

#include "version.h"

#define MAX_SEARCH_FOR_EACH_DIRECTION 100  // bytes

// When researching where the version string is stored within the java launcher we observed that for
// ARM64 (AARCH64) it resides before two strings "openjdk" "java" dc0 11.0.28+6-LTS (40 bytes from
// end) dd0 openjdk (24 bytes from end) dd8 java (16 bytes from end)

////||  o     p     e     n     j     d     k     |--|     j     a     v     a
static char openjdkjavaSignature[] = {0x00, 0x6f, 0x70, 0x65, 0x6e, 0x6a, 0x64, 0x6b,
                                      0x00, 0x00, 0x6a, 0x61, 0x76, 0x61, 0x00};

////||  o     p     e     n     j     d     k     |--|
static char openjdkSignature[] = {0x00, 0x6f, 0x70, 0x65, 0x6e, 0x6a, 0x64, 0x6b, 0x00};

//||  j     a     v     a     |--|
static char javaSignature[] = {0x00, 0x6a, 0x61, 0x76, 0x61, 0x00};

typedef struct signatures_t {
  char *ptr;
  size_t len;
  const char *name;
} signatures_t;

signatures_t signatures[] = {
    {.ptr = openjdkjavaSignature,
     .len = sizeof(openjdkjavaSignature),
     .name = "openjdkjavaSignature"},
    {.ptr = openjdkSignature, .len = sizeof(openjdkSignature), .name = "openjdkSignature"},
    {.ptr = javaSignature, .len = sizeof(javaSignature), .name = "javaSignature"}
};

size_t signatures_len = sizeof(signatures) / sizeof(signatures[0]);
// while for amd64 (X86_64) it is following those two strings:
// 2041 openjdk (39 bytes from end)
// 2049 java (31 bytes from end)
// 2052 11.0.28+6-LTS (22 bytes from end)
// This was concluded after sampling 88 JVM's on both architectures using the available
// containers.

/**
 * @brief This function searches for strings located between two NULL characters ('\0').
 * Once such a string is identified, it attempts to parse the semver from it.
 * The search stops when a successful parse is made.
 *
 * @param low the lower end of the search area
 * @param high the higher end of the search area
 * @return const char*
 */
static const char *jvm_find_semver_backward(
    const unsigned char *low,
    const unsigned char *high,
    semver_t *semver_version
) {
  if (!high || !low || high <= low) {
    return NULL;
  }

  // stay in bounds :)
  while (high > low) {
    if (*--high) {
      continue; /* we stop when we hit the first non-NULL \0 char */
    }

    // now we want to find the next NULL (\0) char
    const unsigned char *candidate = high;
    while (candidate > low && candidate[-1]) {
      candidate--; /* we stop when we hit the first non-NULL \0 char */
    }

    if (candidate <= low || candidate[-1] || candidate == high) {
      continue;
    }

    if (semver_from_string((const char *)candidate, semver_version)) {
      return (const char *)candidate;
    }
  }

  return NULL;
}

static const char *jvm_find_semver_forward(
    const unsigned char *low,
    const unsigned char *high,
    semver_t *semver_version
) {
  if (!high || !low || high <= low) {
    return NULL;
  }

  const unsigned char *p = low;
  while (p < high) {
    // Find the start of the next candidate: it must be the first non-NULL
    // character after a NULL, or at low if low itself is non-NULL.
    while (p < high && *p == '\0') {
      p++;
    }

    if (p >= high) {
      break;
    }

    // p now points to the first non-NULL character of a potential string.
    const unsigned char *candidate = p;

    // Walk until the next NULL or we hit high.
    while (p < high && *p != '\0') {
      p++;
    }

    // Now [candidate, p) is the candidate string (p is either high or '\0').
    // Ensure it is properly NULL-terminated within bounds.
    if (p > high || candidate >= p) {
      continue;
    }

    if (semver_from_string((const char *)candidate, semver_version) && semver_version->major != 0) {
      return (const char *)candidate;
    }
    // If p < high and *p == '\0', the loop continues to find the next string.
    // If p == high, we'll exit on the outer while check.
  }

  return NULL;
}

bool version_near_signature(
    const uintptr_t signature,
    uintptr_t min,
    uintptr_t max,
    version_tuple_t *version
) {
  const char *found_version = NULL;

  uintptr_t search_low = 0;
  uintptr_t search_high = 0;

  switch (platform_architecture()) {
    case ARCH_AARCH64:
      // search before the signature
      search_high = signature;
      search_low = signature - MAX_SEARCH_FOR_EACH_DIRECTION > min
                       ? signature - MAX_SEARCH_FOR_EACH_DIRECTION
                       : min;
      found_version =
          jvm_find_semver_backward((void *)search_low, (void *)search_high, &version->semver);
      break;

    case ARCH_X86_64:
      // search after the signature
      search_high = signature + MAX_SEARCH_FOR_EACH_DIRECTION > max
                        ? max
                        : signature + MAX_SEARCH_FOR_EACH_DIRECTION;
      search_low = signature;
      found_version =
          jvm_find_semver_forward((void *)search_low, (void *)search_high, &version->semver);
      break;

    default:
      DD_LOG_DEBUG("Unsupported architecture, we shouldn't be here!");

      return false;
  }

  DD_LOG_DEBUG(
      "searching between %p-%p, signature: %p", (void *)search_low, (void *)search_high,
      (void *)signature
  );

  if (found_version) {
    // we found a candidate for a java version string
    strncpy(version->string, (void *)found_version, VERSION_STRING_MAX - 1);
    version->string[VERSION_STRING_MAX - 1] = '\0';
    DD_LOG_DEBUG("Found Java Version @ %p: '%s'", (void *)found_version, found_version);
    return true;
  }

  return false;
}

/**
 * @brief This will implement the search strategy;
 * We start by looking for one of the signatures (openjdk, java)
 * If we found one of them we continue to search either forward or backward (depending on the
 * architecture)
 *
 * @param buffer
 * @param buffer_len
 * @return
 */
static bool jvm_extract_version(void *buffer, size_t buffer_len, version_tuple_t *version) {
  uintptr_t signature = 0;
  uintptr_t min = (uintptr_t)buffer;
  uintptr_t max = (uintptr_t)buffer + buffer_len;
  uintptr_t search = (uintptr_t)buffer;

  for (size_t i = 0; i < signatures_len; i++) {
    search = (uintptr_t)buffer;
    while (search < max) {
      size_t remaining_len = max - search;
      signature =
          (uintptr_t)memmem((void *)search, remaining_len, signatures[i].ptr, signatures[i].len);
      if (!signature) {
        break;
      }

      DD_LOG_DEBUG("Found a signature @ %p!", (void *)signature);

      if (version_near_signature(signature, min, max, version)) {
        return true;
      }
      search = signature + signatures[i].len;
    }
  }

  DD_LOG_DEBUG("None of the JVM signatures were found, aborting version extraction!");
  return false;
}

static int jvm_try_to_extract_version_from_sections(
    struct dl_phdr_info *info,
    __attribute__((unused)) size_t size,
    void *data
) {
  if (!data) {
    return 0;
  }
  version_tuple_t *version = (version_tuple_t *)data;
  // going over all memory mapped sections
  for (size_t i = 0; i < info->dlpi_phnum; i++) {
    // find the a data section (Readable, and PT_LOAD)
    if (((uintmax_t)info->dlpi_phdr[i].p_flags & (PF_R)) != (PF_R)) {
      continue;
    }

    if (info->dlpi_phdr[i].p_type != PT_LOAD) {
      continue;
    }

    // we do p_filesz to make sure we dont waste time on parsing bss
    bool res = jvm_extract_version(
        (void *)(info->dlpi_addr + info->dlpi_phdr[i].p_vaddr), info->dlpi_phdr[i].p_filesz, version
    );
    if (res) {
      return 1;
    }
  }
  return 0;
}

void jvm_version_extraction(version_tuple_t *version) {
  dl_iterate_phdr(jvm_try_to_extract_version_from_sections, version);
  version->init = true;  // for Java we don't expect for anything to change later on.
}
