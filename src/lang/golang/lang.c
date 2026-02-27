#define _GNU_SOURCE
#include <limits.h>
#include <link.h>
#include <string.h>

#include <dd/crashtracker.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/telemetry.h>
#include <dd/version.h>

#include "golang.h"

// CGo bridge symbol - present in CGo-enabled Go binaries.
// Used as a fast negative gate: if absent, this is not a CGo binary.
EXTERN_WEAK void x_cgo_init(void);

static version_tuple_t version = {.init = false};
static bool cgo_enabled = false;

// Go buildinfo format references:
// - Reader-side constants/offsets/flags:
//   https://go.dev/src/debug/buildinfo/buildinfo.go
// - Linker-side writer for blob layout and inline string encoding:
//   https://go.dev/src/cmd/link/internal/ld/data.go
// .go.buildinfo magic header (14 bytes): "\xff Go buildinf:"
// Present in all Go binaries since Go 1.13.
static const unsigned char go_buildinfo_magic[] = {
    0xff, 0x20, 0x47, 0x6f, 0x20, 0x62, 0x75, 0x69, 0x6c, 0x64, 0x69, 0x6e, 0x66, 0x3a,
};
static const char go_buildinfo_cgo_enabled_marker[] = "CGO_ENABLED=1";

// Derived from Go buildinfo header layout in Go source:
// https://go.dev/src/debug/buildinfo/buildinfo.go
// magic[0:14], pointer size at byte 14, and flags at byte 15.
// Inline encoding is flagged with bit 0x02 in the flags byte.
#define GO_BUILDINFO_MAGIC_LEN sizeof(go_buildinfo_magic)
#define GO_BUILDINFO_HEADER_LEN 16  // 14 magic + 1 ptrsize + 1 flags
#define GO_BUILDINFO_FLAG_INLINE 0x02
#define GO_UVARINT_MAX_BYTES ((sizeof(size_t) * CHAR_BIT + 6) / 7)

// Searching mapped ELF segments can cross ASan global redzones in test binaries.
// Mirror the nginx scanner approach and perform raw memmem without ASan instrumentation.
__attribute__((no_sanitize("address"))) static void *out_of_bounds_memmem(
    const void *haystack,
    size_t haystacklen,
    const void *needle,
    size_t needlelen
) {
  return memmem(haystack, haystacklen, needle, needlelen);
}

__attribute__((no_sanitize("address"))) static bool
golang_has_plausible_buildinfo_header(const unsigned char *header, size_t avail) {
  if (!header || avail < GO_BUILDINFO_HEADER_LEN) {
    return false;
  }

  for (size_t i = 0; i < GO_BUILDINFO_MAGIC_LEN; i++) {
    if (header[i] != go_buildinfo_magic[i]) {
      return false;
    }
  }

  unsigned char ptr_size = header[14];
  if (ptr_size != 4u && ptr_size != 8u) {
    return false;
  }

  unsigned char flags = header[15];
  if ((flags & (unsigned char)~0x03u) != 0u) {
    return false;
  }

  return true;
}

static inline void golang_reset_parsed_state(void) {
  version.semver = (semver_t){0};
  version.string[0] = '\0';
  cgo_enabled = false;
}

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
 * The inline format stores varint-prefixed UTF-8 strings after the
 * 16-byte header. Depending on Go version/toolchain, there may be two
 * pointer-sized zero words before the first string. The first string is
 * the Go version (e.g., "go1.21.0").
 *
 * For pre-1.18 pointer-based format, we detect the Go runtime but cannot
 * extract the version string (it requires pointer dereferencing).
 *
 * @param header Pointer to the start of the buildinfo header (magic bytes).
 * @param avail Number of bytes available from header onwards.
 * @return true if version was extracted, false otherwise.
 */
static bool
golang_parse_inline_strings(const unsigned char *data, size_t remaining, bool *is_cgo_enabled) {
  size_t version_len = 0;
  size_t consumed = read_uvarint(data, remaining, &version_len);
  if (consumed == 0 || version_len == 0 || version_len > remaining - consumed) {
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

  // The second varint-prefixed string contains module/settings data.
  // We use it to gate to CGO-enabled builds without relying on symbol exporting.
  size_t module_offset = consumed + version_len;
  if (module_offset < remaining) {
    size_t module_len = 0;
    size_t module_prefix_len =
        read_uvarint(data + module_offset, remaining - module_offset, &module_len);

    if (module_prefix_len != 0 && module_len <= remaining - module_offset - module_prefix_len) {
      const unsigned char *module_data = data + module_offset + module_prefix_len;
      if (out_of_bounds_memmem(
              module_data, module_len, go_buildinfo_cgo_enabled_marker,
              sizeof(go_buildinfo_cgo_enabled_marker) - 1
          ) != NULL) {
        if (is_cgo_enabled) {
          *is_cgo_enabled = true;
        }
      }
    }
  }

  return true;
}

static bool
golang_parse_buildinfo_inline(const unsigned char *header, size_t avail, bool *is_cgo_enabled) {
  if (is_cgo_enabled) {
    *is_cgo_enabled = false;
  }

  if (avail < GO_BUILDINFO_HEADER_LEN) {
    DD_LOG_DEBUG(
        "go buildinfo header too short: avail=%zu, required=%d", avail, GO_BUILDINFO_HEADER_LEN
    );

    return false;
  }

  unsigned char flags = header[15];
  if (!(flags & GO_BUILDINFO_FLAG_INLINE)) {
    DD_LOG_DEBUG("go buildinfo uses pointer-based format (pre-1.18)");
    return false;
  }

  const unsigned char *data = header + GO_BUILDINFO_HEADER_LEN;
  size_t remaining = avail - GO_BUILDINFO_HEADER_LEN;

  // Try the historical inline layout (strings start immediately after header).
  if (golang_parse_inline_strings(data, remaining, is_cgo_enabled)) {
    return true;
  }

  // Go binaries may keep two pointer-sized words after the header even in inline mode.
  size_t ptr_size = (size_t)header[14];
  size_t with_ptr_slots_offset = ptr_size * 2;
  if (ptr_size > 0 && with_ptr_slots_offset < remaining) {
    if (golang_parse_inline_strings(
            data + with_ptr_slots_offset, remaining - with_ptr_slots_offset, is_cgo_enabled
        )) {
      return true;
    }
  }

  DD_LOG_DEBUG("failed to read go version from buildinfo");
  return false;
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

    unsigned char *segment = (unsigned char *)(info->dlpi_addr + info->dlpi_phdr[i].p_vaddr);
    size_t segment_len = info->dlpi_phdr[i].p_filesz;

    unsigned char *search_start = segment;
    while (search_start < segment + segment_len) {
      size_t remaining = (size_t)((segment + segment_len) - search_start);
      if (remaining < GO_BUILDINFO_MAGIC_LEN) {
        break;
      }

      unsigned char *match =
          out_of_bounds_memmem(search_start, remaining, go_buildinfo_magic, GO_BUILDINFO_MAGIC_LEN);
      if (!match) {
        break;
      }

      *found = true;
      size_t offset = (size_t)(match - segment);
      size_t avail = segment_len - offset;

      if (golang_has_plausible_buildinfo_header(match, avail)) {
        golang_parse_buildinfo_inline((const unsigned char *)match, avail, &cgo_enabled);
        return 1;
      }

      search_start = match + 1;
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
  golang_reset_parsed_state();

  bool found = false;
  dl_iterate_phdr(golang_sections_cb, &found);
  return found;
}

bool golang_match(void) {
  DD_STAGE(GOLANG_MATCH);

  // Reset version state
  version = (version_tuple_t){0};

  // Detect Go by scanning for .go.buildinfo magic in ELF segments.
  if (!golang_find_buildinfo()) {
    DD_LOG_DEBUG("no .go.buildinfo found");
    return false;
  }

  // Fast path when dynamic symbol resolution can see runtime/cgo bridge symbol.
  // Fallback to buildinfo CGO setting for binaries that don't export x_cgo_init.
  if (!x_cgo_init && !cgo_enabled) {
    DD_LOG_DEBUG("go buildinfo found but runtime is not CGO-enabled");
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

  // Go support is detection-only in C for now: emit injector telemetry directly
  // and intentionally skip env injection/re-exec.
  DD_LOG_INFO("go runtime detected, submitting detection-only telemetry from C");
  TELEMETRY_INCR("inject.success");
}

language_operations const golang_operations = {
    .codename = "go",
    .get_version = golang_get_version,
    .is_match = golang_match,
    .inject = golang_inject,
    .update_workload_selection = NULL,
};
