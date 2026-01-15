#define _GNU_SOURCE
#include <ctype.h>
#include <link.h>
#include <string.h>

#include <dd/log.h>
#include <dd/version.h>

#include "version.h"

#define MAX_SEARCH_LEN 1200  // bytes

// Nginx stores its version string in the format "nginx/X.Y.Z" in rodata section
// We search for the signature "nginx/" followed by the version number

// nginx/
static const char nginxSignature[] = "nginx/";

/**
 * @brief This function searches for a version string immediately following the "nginx/" signature.
 * The version string is expected to be in the format X.Y.Z
 *
 * @param signature_ptr pointer to the signature location
 * @param buffer_end the end of the search buffer
 * @param semver_version output parameter for the parsed version
 * @return const char* pointer to the version string, or NULL if not found
 */
static const char *nginx_find_semver_after_signature(
    const unsigned char *signature_ptr,
    const unsigned char *buffer_end,
    semver_t *semver_version
) {
  if (!signature_ptr || !buffer_end || signature_ptr >= buffer_end) {
    return NULL;
  }

  // Move past the signature to where the version should start
  const unsigned char *version_start = signature_ptr + sizeof(nginxSignature) - 1;

  if (version_start >= buffer_end) {
    return NULL;
  }

  // Find the end of the version string (terminated by space, null, or a new-line)
  const unsigned char *version_end = version_start;
  size_t max_version_len = (size_t)(buffer_end - version_start);
  if (max_version_len > MAX_SEARCH_LEN) {
    max_version_len = MAX_SEARCH_LEN;
  }

  // Find the end of the version string
  while (version_end < version_start + max_version_len && *version_end != '\0' &&
         *version_end != ' ' && *version_end != '\n' && *version_end != '\r') {
    version_end++;
  }

  // Create a temporary buffer to hold the version string
  size_t version_len = (size_t)(version_end - version_start);
  if (version_len == 0 || version_len > VERSION_STRING_MAX - 1) {
    return NULL;
  }

  char temp_version[VERSION_STRING_MAX];
  memcpy(temp_version, version_start, version_len);
  temp_version[version_len] = '\0';

  DD_LOG_DEBUG("Candidate version string: '%s'", temp_version);

  // Try to parse the version
  if (semver_from_string(temp_version, semver_version) && semver_version->major != 0) {
    return (const char *)version_start;
  }

  return NULL;
}

/**
 * @brief This will implement the search strategy for nginx version extraction.
 * We look for the "nginx/" signature in the rodata section and extract the version
 * that immediately follows it. We search for all occurrences until we find a valid version.
 *
 * @param buffer pointer to the memory buffer to search
 * @param buffer_len length of the buffer
 * @param version output parameter for the extracted version
 * @return bool true if version was successfully extracted, false otherwise
 */
static bool nginx_extract_version(void *buffer, size_t buffer_len, version_tuple_t *version) {
  unsigned char *search_start = (unsigned char *)buffer;
  size_t remaining_len = buffer_len;
  const unsigned char *buffer_end = (unsigned char *)buffer + buffer_len;

  // Search for all occurrences of "nginx/" until we find a valid version
  while (remaining_len > 0) {
    unsigned char *signature_ptr =
        memmem(search_start, remaining_len, nginxSignature, sizeof(nginxSignature) - 1);

    if (!signature_ptr) {
      DD_LOG_DEBUG("Could not find 'nginx/' signature");
      return false;
    }

    DD_LOG_DEBUG("Found nginx/ signature @ %p", (void *)signature_ptr);

    const char *found_version =
        nginx_find_semver_after_signature(signature_ptr, buffer_end, &version->semver);

    if (found_version) {
      // Extract the full version string for storage
      const unsigned char *version_end = (const unsigned char *)found_version;
      const unsigned char *max_read_end = (const unsigned char *)signature_ptr + MAX_SEARCH_LEN;
      const unsigned char *safe_buffer_end = (buffer_end < max_read_end) ? buffer_end : max_read_end;

      while (version_end < safe_buffer_end && *version_end != '\0' && *version_end != ' ' &&
             *version_end != '\n' && *version_end != '\r' &&
             (version_end - (const unsigned char *)found_version) < VERSION_STRING_MAX - 1) {
        version_end++;
      }

      size_t version_len = (size_t)(version_end - (const unsigned char *)found_version);
      strncpy(version->string, found_version, version_len);
      version->string[version_len] = '\0';

      DD_LOG_DEBUG("Found Nginx Version @ %p: '%s'", (void *)found_version, version->string);
      return true;
    }

    // Move past this occurrence and continue searching
    size_t offset = (size_t)(signature_ptr - search_start) + sizeof(nginxSignature) - 1;
    search_start = signature_ptr + sizeof(nginxSignature) - 1;
    remaining_len -= offset;
  }

  return false;
}

static int nginx_try_to_extract_version_from_sections(
    struct dl_phdr_info *info,
    __attribute__((unused)) size_t size,
    void *data
) {
  if (!data) {
    return 0;
  }

  version_tuple_t *version = (version_tuple_t *)data;

  // Going over all memory mapped sections
  for (size_t i = 0; i < info->dlpi_phnum; i++) {
    // Find a readable section (PT_LOAD with PF_R flag)
    if (((uintmax_t)info->dlpi_phdr[i].p_flags & (PF_R)) != (PF_R)) {
      continue;
    }

    if (info->dlpi_phdr[i].p_type != PT_LOAD) {
      continue;
    }

    size_t search_len = info->dlpi_phdr[i].p_filesz;
    if (search_len > MAX_SEARCH_LEN) {
      search_len = MAX_SEARCH_LEN;
    }

    bool res = nginx_extract_version(
        (void *)(info->dlpi_addr + info->dlpi_phdr[i].p_vaddr), search_len, version
    );

    if (res) {
      return 1;  // Stop iteration, we found the version
    }
  }

  return 1;
}

void nginx_version_extraction(version_tuple_t *version) {
  if (!version) {
    return;
  }

  dl_iterate_phdr(nginx_try_to_extract_version_from_sections, version);
  version->init = true;
}
