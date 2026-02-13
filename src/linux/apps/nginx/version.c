#define _GNU_SOURCE
#include <ctype.h>
#include <link.h>
#include <stdint.h>
#include <string.h>

#include <dd/log.h>
#include <dd/telemetry.h>
#include <dd/version.h>

#include "version.h"

// Nginx stores its version string in the format "nginx/X.Y.Z" in rodata section
// We search for the signature "nginx/" followed by the version number

static const char nginxSignature[] = "nginx/";

/**
 * @brief Finds the end of a version string candidate by scanning until a terminator is found
 * or VERSION_STRING_MAX is reached.
 *
 * @param candidate_start Pointer to the start of the version string candidate
 * @param buffer_end Pointer to the end of the searchable buffer
 * @return const unsigned char* Pointer to the end of the version string candidate
 */
static const unsigned char *
find_version_candidate_end(const unsigned char *candidate_start, const unsigned char *buffer_end) {
  if (!candidate_start || !buffer_end || candidate_start >= buffer_end) {
    return candidate_start;
  }

  const unsigned char *candidate_end = candidate_start;
  const unsigned char *max_end = candidate_start + VERSION_STRING_MAX - 1;
  const unsigned char *safe_buffer_end = (buffer_end < max_end) ? buffer_end : max_end;

  while (candidate_end < safe_buffer_end && *candidate_end != '\0' && *candidate_end != ' ' &&
         *candidate_end != '\n' && *candidate_end != '\r') {
    candidate_end++;
  }

  return candidate_end;
}

/**
 * @brief This function searches for a version string immediately following the "nginx/" signature.
 * The version string is expected to be in the format X.Y.Z
 *
 * @param signature_ptr pointer to the signature location
 * @param buffer_end the end of the search buffer
 * @param semver_version output parameter for the parsed version
 * @param version_len_out output parameter for the length of the version string
 * @return const char* pointer to the version string, or NULL if not found
 */
static const char *nginx_find_semver_after_signature(
    const unsigned char *signature_ptr,
    const unsigned char *buffer_end,
    semver_t *semver_version,
    size_t *version_len_out
) {
  if (!signature_ptr || !buffer_end || signature_ptr >= buffer_end) {
    return NULL;
  }

  // Move past the signature to where the version should start
  const unsigned char *version_start = signature_ptr + sizeof(nginxSignature) - 1;

  if (version_start >= buffer_end) {
    return NULL;
  }

  // Find the end of the version string candidate
  const unsigned char *version_end = find_version_candidate_end(version_start, buffer_end);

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
  if (semver_from_string(temp_version, semver_version)) {
    if (version_len_out) {
      *version_len_out = version_len;
    }
    return (const char *)version_start;
  }

  return NULL;
}

/**
 * @brief Wrapper around memmem to allow ASAN suppression for out-of-bounds reads
 * that may occur when searching near the end of mapped memory regions.
 *
 * @param haystack pointer to the memory to search
 * @param haystacklen length of the haystack
 * @param needle pointer to the pattern to search for
 * @param needlelen length of the needle
 * @return void* pointer to the first occurrence of needle in haystack, or NULL if not found
 */
__attribute__((no_sanitize("address"))) static void *out_of_bounds_memmem(
    const void *haystack,
    size_t haystacklen,
    const void *needle,
    size_t needlelen
) {
  return memmem(haystack, haystacklen, needle, needlelen);
}

/**
 * @brief This will implement the search strategy for nginx version extraction.
 * We look for the "nginx/" signature in the .rodata section and extract the version
 * that immediately follows it. We search for all occurrences until we find a valid version.
 *
 * @param buffer pointer to the memory buffer to search
 * @param buffer_len length of the buffer
 * @param version output parameter for the extracted version
 * @return bool true if version was successfully extracted, false otherwise
 */
static bool nginx_extract_version(void *buffer, size_t buffer_len, version_tuple_t *version) {
  unsigned char *search_start = (unsigned char *)buffer;
  const unsigned char *buffer_end = (unsigned char *)buffer + buffer_len;

  // Search for all occurrences of "nginx/" until we find a valid version
  while (search_start < buffer_end) {
    // Calculate how many bytes we can safely search from current position
    size_t remaining_len = (size_t)(buffer_end - search_start);

    // Need at least signature length to search
    if (remaining_len < sizeof(nginxSignature) - 1) {
      break;
    }

    unsigned char *signature_ptr = out_of_bounds_memmem(
        search_start, remaining_len, nginxSignature, sizeof(nginxSignature) - 1
    );

    if (!signature_ptr) {
      DD_LOG_DEBUG("Could not find 'nginx/' signature");
      return false;
    }

    DD_LOG_DEBUG("Found nginx/ signature @ %p", (void *)signature_ptr);

    size_t version_len = 0;
    const char *found_version = nginx_find_semver_after_signature(
        signature_ptr, buffer_end, &version->semver, &version_len
    );

    if (found_version && version_len > 0) {
      strncpy(version->string, found_version, version_len);
      version->string[version_len] = '\0';

      size_t offset = (size_t)(signature_ptr - (unsigned char *)buffer);
      TELEMETRY_DISTRIBUTION("nginx.version_offset", (double)offset);
      DD_LOG_DEBUG("Found Nginx Version @ %p: '%s'", (void *)found_version, version->string);
      return true;
    }

    // Move past this occurrence and continue searching
    search_start = signature_ptr + sizeof(nginxSignature) - 1;
  }

  return false;
}

/**
 * @brief Search for nginx version in segments matching the given flags.
 *
 * @param info ELF program header info
 * @param version output parameter for the extracted version
 * @param required_flags flags that must be set (e.g., PF_R)
 * @param excluded_flags flags that must NOT be set (e.g., PF_X | PF_W)
 * @return true if version was found, false otherwise
 */
static bool nginx_search_segments_for_version(
    struct dl_phdr_info *info,
    version_tuple_t *version,
    uint32_t required_flags,
    uint32_t excluded_flags
) {
  for (size_t i = 0; i < info->dlpi_phnum; i++) {
    if (info->dlpi_phdr[i].p_type != PT_LOAD) {
      continue;
    }

    uint32_t flags = info->dlpi_phdr[i].p_flags;

    // Check required flags are present and excluded flags are absent
    if ((flags & required_flags) != required_flags) {
      continue;
    }
    if ((flags & excluded_flags) != 0) {
      continue;
    }

    // Search the PT_LOAD section (use file size, not memory size, to avoid searching BSS)
    size_t segment_size = info->dlpi_phdr[i].p_filesz;

    bool res = nginx_extract_version(
        (void *)(info->dlpi_addr + info->dlpi_phdr[i].p_vaddr), segment_size, version
    );

    if (res) {
      return true;
    }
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

  // First pass: search read-only segments (.rodata) - PF_R only, no PF_X or PF_W
  // This is the fast path for modern linkers that separate .rodata
  if (nginx_search_segments_for_version(info, version, PF_R, PF_X | PF_W)) {
    return 1;  // Stop iteration, we found the version
  }

  // Fallback: search read+execute segments (.text) for traditional linkers
  // that may combine .rodata with .text (PF_R | PF_X)
  if (nginx_search_segments_for_version(info, version, PF_R | PF_X, PF_W)) {
    return 1;  // Stop iteration, we found the version
  }

  return 0;  // Continue to next loaded object
}

void nginx_version_extraction(version_tuple_t *version) {
  if (!version) {
    return;
  }

  dl_iterate_phdr(nginx_try_to_extract_version_from_sections, version);
  // Prevent re-extraction; check string[0] for success
  version->init = true;
}
