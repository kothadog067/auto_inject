#define _GNU_SOURCE
#include <limits.h>
#include <link.h>
#include <string.h>

#include <dd/crashtracker.h>
#include <dd/envs_injector.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/telemetry.h>
#include <dd/version.h>

#include "golang.h"

// CGo bridge symbol - present in CGo-enabled Go binaries.
// Used as a fast negative gate: if absent, this is not a CGo binary.
EXTERN_WEAK void x_cgo_init(void);

static version_tuple_t version = {.init = false};

// .go.buildinfo magic header (14 bytes): "\xff Go buildinf:"
// Present in all Go binaries since Go 1.13.
static const unsigned char go_buildinfo_magic[] = {
    0xff, 0x20, 0x47, 0x6f, 0x20, 0x62, 0x75, 0x69, 0x6c, 0x64, 0x69, 0x6e, 0x66, 0x3a,
};

#define GO_BUILDINFO_MAGIC_LEN sizeof(go_buildinfo_magic)
#define GO_BUILDINFO_HEADER_LEN 16  // 14 magic + 1 ptrsize + 1 flags
#define GO_BUILDINFO_FLAG_INLINE 0x02
#define GO_UVARINT_MAX_BYTES ((sizeof(size_t) * CHAR_BIT + 6) / 7)

/**
 * @brief Read an unsigned varint from a buffer (Go encoding/binary format).
 *
 * @param buf The buffer to read from.
 * @param buf_len Available bytes in buffer.
 * @param out Output parameter for the decoded value.
 * @return Number of bytes consumed, or 0 on error/overflow.
 */
static size_t read_uvarint(const unsigned char *buf, size_t buf_len, size_t *out) {
  if (!buf || !out || buf_len == 0) {
    return 0;
  }

  *out = 0;
  size_t shift = 0;
  for (size_t i = 0; i < buf_len && i < GO_UVARINT_MAX_BYTES; i++) {
    size_t chunk = (size_t)(buf[i] & 0x7f);
    if (shift >= sizeof(size_t) * CHAR_BIT || chunk > (SIZE_MAX >> shift)) {
      return 0;
    }

    *out |= chunk << shift;
    if ((buf[i] & 0x80u) == 0u) {
      return i + 1;
    }
    shift += 7;
  }
  return 0;
}

/**
 * @brief Parse Go version from buildinfo inline format (Go 1.18+).
 *
 * The inline format stores varint-prefixed UTF-8 strings starting at
 * offset 16 in the buildinfo header. The first string is the Go version
 * (e.g., "go1.21.0").
 *
 * For pre-1.18 pointer-based format, we detect the Go runtime but cannot
 * extract the version string (it requires pointer dereferencing).
 *
 * @param header Pointer to the start of the buildinfo header (magic bytes).
 * @param avail Number of bytes available from header onwards.
 * @return true if version was extracted, false otherwise.
 */
static bool golang_parse_buildinfo_inline(const unsigned char *header, size_t avail) {
  if (avail < GO_BUILDINFO_HEADER_LEN) {
    return false;
  }

  unsigned char flags = header[15];
  if (!(flags & GO_BUILDINFO_FLAG_INLINE)) {
    DD_LOG_DEBUG("go buildinfo uses pointer-based format (pre-1.18)");
    return false;
  }

  const unsigned char *data = header + GO_BUILDINFO_HEADER_LEN;
  size_t remaining = avail - GO_BUILDINFO_HEADER_LEN;

  size_t version_len = 0;
  size_t consumed = read_uvarint(data, remaining, &version_len);
  if (consumed == 0 || version_len == 0 || version_len > remaining - consumed) {
    DD_LOG_DEBUG("failed to read go version from buildinfo");
    return false;
  }

  const char *version_str = (const char *)(data + consumed);

  // Go version strings start with "go" prefix (e.g., "go1.21.0")
  const char *ver_start = version_str;
  size_t ver_len = version_len;
  if (ver_len >= 2 && ver_start[0] == 'g' && ver_start[1] == 'o') {
    ver_start += 2;
    ver_len -= 2;
  }

  size_t copy_len = ver_len < VERSION_STRING_MAX - 1 ? ver_len : VERSION_STRING_MAX - 1;
  memcpy(version.string, ver_start, copy_len);
  version.string[copy_len] = '\0';

  semver_from_string(version.string, &version.semver);
  return true;
}

static int
golang_sections_cb(struct dl_phdr_info *info, __attribute__((unused)) size_t size, void *data) {
  bool *found = (bool *)data;

  for (size_t i = 0; i < info->dlpi_phnum; i++) {
    // Find readable PT_LOAD segments
    if (((uintmax_t)info->dlpi_phdr[i].p_flags & PF_R) != PF_R) {
      continue;
    }

    if (info->dlpi_phdr[i].p_type != PT_LOAD) {
      continue;
    }

    void *segment = (void *)(info->dlpi_addr + info->dlpi_phdr[i].p_vaddr);
    size_t segment_len = info->dlpi_phdr[i].p_filesz;

    void *match = memmem(segment, segment_len, go_buildinfo_magic, GO_BUILDINFO_MAGIC_LEN);
    if (match) {
      *found = true;
      size_t offset = (size_t)((unsigned char *)match - (unsigned char *)segment);
      size_t avail = segment_len - offset;
      golang_parse_buildinfo_inline((const unsigned char *)match, avail);
      return 1;
    }
  }

  return 0;
}

/**
 * @brief Scan ELF PT_LOAD segments for .go.buildinfo magic bytes.
 *
 * If found, attempts to extract the Go version from the inline format
 * (Go 1.18+). For older formats, the Go runtime is detected but the
 * version remains unset.
 *
 * @return true if .go.buildinfo was found, false otherwise.
 */
bool golang_find_buildinfo(void) {
  version.semver = (semver_t){0};
  version.string[0] = '\0';

  bool found = false;
  dl_iterate_phdr(golang_sections_cb, &found);
  return found;
}

bool golang_match(void) {
  DD_STAGE(GOLANG_MATCH);

  // Reset version state
  version = (version_tuple_t){0};

  // Fast gate: x_cgo_init is present in CGo-enabled Go binaries.
  if (!x_cgo_init) {
    return false;
  }

  // Confirm by scanning for .go.buildinfo magic in ELF segments
  if (!golang_find_buildinfo()) {
    DD_LOG_DEBUG("x_cgo_init present but no .go.buildinfo found");
    return false;
  }

  version.init = true;
  return true;
}

const version_tuple_t *golang_get_version(void) {
  if (!version.init) {
    golang_find_buildinfo();
    version.init = true;
  }

  return (const version_tuple_t *)&version;
}

void golang_inject(void) {
  DD_STAGE(GOLANG_INJECT);

  DD_LOG_INFO("go runtime detected, emitting telemetry (injection not supported)");
  TELEMETRY_INCR("inject.detected", "language:go");

  // Maintain standard flow: call envs_injector with no language-specific envs.
  // This ensures the go processor still runs for shell script handling, etc.
  envs_injector_inject(NULL);
}

language_operations const golang_operations = {
    .codename = "go",
    .get_version = golang_get_version,
    .is_match = golang_match,
    .inject = golang_inject,
    .update_workload_selection = NULL,
};
