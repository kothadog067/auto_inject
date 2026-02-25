#define _GNU_SOURCE

#include <dd/platform.h>
#include <dd/version.h>

#include "../lang/golang/golang.h"
#include "mocks/mock_dl_iterate_phdr.h"

#include "test.h"
#include "utils.h"

// Forward-declare internal functions for testing
bool golang_match(void);
bool golang_find_buildinfo(void);
const version_tuple_t *golang_get_version(void);

// .go.buildinfo magic bytes (14 bytes): "\xff Go buildinf:"
static const unsigned char go_magic[] = {
    0xff, 0x20, 0x47, 0x6f, 0x20, 0x62, 0x75, 0x69, 0x6c, 0x64, 0x69, 0x6e, 0x66, 0x3a,
};

/**
 * @brief Place Go buildinfo with inline format (Go 1.18+) into a buffer.
 *
 * Layout: [14 magic] [1 ptrsize] [1 flags] [varint version_len] [version bytes]
 *
 * @param buffer Destination buffer (must be large enough).
 * @param offset Byte offset within buffer to place the header.
 * @param go_version The Go version string (e.g., "go1.21.0").
 */
static size_t write_uvarint(uint8_t *buf, size_t value) {
  size_t i = 0;
  do {
    uint8_t byte = (uint8_t)(value & 0x7f);
    value >>= 7;
    if (value != 0) {
      byte |= 0x80;
    }
    buf[i++] = byte;
  } while (value != 0);
  return i;
}

static void place_buildinfo_inline(uint8_t *buffer, size_t offset, const char *go_version) {
  memcpy(buffer + offset, go_magic, sizeof(go_magic));
  buffer[offset + 14] = 8;     // pointer size = 8 (64-bit)
  buffer[offset + 15] = 0x03;  // flags: inline (0x02) | little-endian (0x01)

  size_t ver_len = strlen(go_version);
  size_t varint_len = write_uvarint(buffer + offset + 16, ver_len);
  memcpy(buffer + offset + 16 + varint_len, go_version, ver_len);
}

/**
 * @brief Place Go buildinfo with pointer-based format (pre-1.18) into a buffer.
 *
 * Only the magic + header bytes are placed. No inline version data.
 */
static void place_buildinfo_pointer_format(uint8_t *buffer, size_t offset) {
  memcpy(buffer + offset, go_magic, sizeof(go_magic));
  buffer[offset + 14] = 8;     // pointer size = 8 (64-bit)
  buffer[offset + 15] = 0x01;  // flags: little-endian only, no inline flag
}

struct lang_golang {
  char c;
};

UTEST_F_SETUP(lang_golang) {
  SUPRESS_UNUSED_WARNING();
  platform_init(NULL);
  // Reset version state (golang_match returns false since x_cgo_init is NULL in test binary)
  golang_match();
}

UTEST_F_TEARDOWN(lang_golang) {
  SUPRESS_UNUSED_WARNING();
  golang_match();
}

// --- Basic properties ---

UTEST_F(lang_golang, codename_is_go) {
  SUPRESS_UNUSED_WARNING();

  EXPECT_STREQ("go", golang_operations.codename);
}

UTEST_F(lang_golang, operations_struct_populated) {
  SUPRESS_UNUSED_WARNING();

  ASSERT_TRUE(golang_operations.is_match != NULL);
  ASSERT_TRUE(golang_operations.get_version != NULL);
  ASSERT_TRUE(golang_operations.inject != NULL);
  ASSERT_TRUE(golang_operations.update_workload_selection == NULL);
}

// --- Weak symbol gate ---

UTEST_F(lang_golang, match_returns_false_without_x_cgo_init) {
  SUPRESS_UNUSED_WARNING();

  // In the test binary, x_cgo_init is a weak symbol that resolves to NULL
  // (no Go runtime is linked). golang_match() should return false immediately.
  ASSERT_FALSE(golang_match());
}

// --- ELF scanning: buildinfo detection ---

UTEST_F(lang_golang, find_buildinfo_not_present) {
  SUPRESS_UNUSED_WARNING();

  // Empty segment with no buildinfo magic
  uint8_t mocked_segment[4096] = {0};

  bool found;
  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    found = golang_find_buildinfo();
  }

  ASSERT_FALSE(found);
}

UTEST_F(lang_golang, find_buildinfo_inline_1_21_0) {
  SUPRESS_UNUSED_WARNING();

  uint8_t mocked_segment[4096] = {0};
  place_buildinfo_inline(mocked_segment, 100, "go1.21.0");

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    bool found = golang_find_buildinfo();
    ASSERT_TRUE(found);

    const version_tuple_t *ver = golang_get_version();
    ASSERT_TRUE(ver->init);
    ASSERT_EQ(ver->semver.major, (size_t)1);
    ASSERT_EQ(ver->semver.minor, (size_t)21);
    ASSERT_EQ(ver->semver.patch, (size_t)0);
    EXPECT_STREQ("1.21.0", ver->string);
  }
}

UTEST_F(lang_golang, find_buildinfo_inline_1_22_5) {
  SUPRESS_UNUSED_WARNING();

  uint8_t mocked_segment[4096] = {0};
  place_buildinfo_inline(mocked_segment, 200, "go1.22.5");

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    bool found = golang_find_buildinfo();
    ASSERT_TRUE(found);

    const version_tuple_t *ver = golang_get_version();
    ASSERT_EQ(ver->semver.major, (size_t)1);
    ASSERT_EQ(ver->semver.minor, (size_t)22);
    ASSERT_EQ(ver->semver.patch, (size_t)5);
    EXPECT_STREQ("1.22.5", ver->string);
  }
}

UTEST_F(lang_golang, find_buildinfo_inline_1_18_0) {
  SUPRESS_UNUSED_WARNING();

  // Go 1.18 is the minimum version with inline buildinfo format
  uint8_t mocked_segment[4096] = {0};
  place_buildinfo_inline(mocked_segment, 100, "go1.18");

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    bool found = golang_find_buildinfo();
    ASSERT_TRUE(found);

    const version_tuple_t *ver = golang_get_version();
    ASSERT_EQ(ver->semver.major, (size_t)1);
    ASSERT_EQ(ver->semver.minor, (size_t)18);
    ASSERT_EQ(ver->semver.patch, (size_t)0);
    EXPECT_STREQ("1.18", ver->string);
  }
}

UTEST_F(lang_golang, find_buildinfo_inline_1_23_0) {
  SUPRESS_UNUSED_WARNING();

  uint8_t mocked_segment[4096] = {0};
  place_buildinfo_inline(mocked_segment, 500, "go1.23.0");

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    bool found = golang_find_buildinfo();
    ASSERT_TRUE(found);

    const version_tuple_t *ver = golang_get_version();
    ASSERT_EQ(ver->semver.major, (size_t)1);
    ASSERT_EQ(ver->semver.minor, (size_t)23);
    ASSERT_EQ(ver->semver.patch, (size_t)0);
    EXPECT_STREQ("1.23.0", ver->string);
  }
}

// --- Pre-1.18 pointer-based format ---

UTEST_F(lang_golang, find_buildinfo_pointer_format_detects_go) {
  SUPRESS_UNUSED_WARNING();

  // Pre-1.18 uses pointer-based format: magic is present but no inline version data.
  // We should detect Go (find_buildinfo returns true) but version remains at 0.0.0.
  uint8_t mocked_segment[4096] = {0};
  place_buildinfo_pointer_format(mocked_segment, 100);

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    bool found = golang_find_buildinfo();
    ASSERT_TRUE(found);

    const version_tuple_t *ver = golang_get_version();
    ASSERT_TRUE(ver->init);
    // No version extracted for pre-1.18
    ASSERT_EQ(ver->semver.major, (size_t)0);
    ASSERT_EQ(ver->semver.minor, (size_t)0);
    ASSERT_EQ(ver->semver.patch, (size_t)0);
  }
}

// --- Edge cases ---

UTEST_F(lang_golang, find_buildinfo_at_offset_zero) {
  SUPRESS_UNUSED_WARNING();

  // Buildinfo at the very start of the segment
  uint8_t mocked_segment[4096] = {0};
  place_buildinfo_inline(mocked_segment, 0, "go1.20.0");

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    bool found = golang_find_buildinfo();
    ASSERT_TRUE(found);

    const version_tuple_t *ver = golang_get_version();
    ASSERT_EQ(ver->semver.major, (size_t)1);
    ASSERT_EQ(ver->semver.minor, (size_t)20);
    ASSERT_EQ(ver->semver.patch, (size_t)0);
    EXPECT_STREQ("1.20.0", ver->string);
  }
}

UTEST_F(lang_golang, version_strips_go_prefix) {
  SUPRESS_UNUSED_WARNING();

  // Verify that "go" prefix is stripped from version string
  uint8_t mocked_segment[4096] = {0};
  place_buildinfo_inline(mocked_segment, 100, "go1.21.3");

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    golang_find_buildinfo();
    const version_tuple_t *ver = golang_get_version();

    // The stored string should be "1.21.3", not "go1.21.3"
    EXPECT_STREQ("1.21.3", ver->string);
  }
}

UTEST_F(lang_golang, version_with_rc_suffix) {
  SUPRESS_UNUSED_WARNING();

  // Go release candidate versions like "go1.21rc1"
  uint8_t mocked_segment[4096] = {0};
  place_buildinfo_inline(mocked_segment, 100, "go1.21rc1");

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    golang_find_buildinfo();
    const version_tuple_t *ver = golang_get_version();

    // semver_from_string stops at first non-numeric after component
    ASSERT_EQ(ver->semver.major, (size_t)1);
    ASSERT_EQ(ver->semver.minor, (size_t)21);
    ASSERT_EQ(ver->semver.patch, (size_t)0);
    EXPECT_STREQ("1.21rc1", ver->string);
  }
}

UTEST_F(lang_golang, version_with_beta_suffix) {
  SUPRESS_UNUSED_WARNING();

  uint8_t mocked_segment[4096] = {0};
  place_buildinfo_inline(mocked_segment, 100, "go1.22beta1");

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    golang_find_buildinfo();
    const version_tuple_t *ver = golang_get_version();

    ASSERT_EQ(ver->semver.major, (size_t)1);
    ASSERT_EQ(ver->semver.minor, (size_t)22);
    ASSERT_EQ(ver->semver.patch, (size_t)0);
    EXPECT_STREQ("1.22beta1", ver->string);
  }
}

UTEST_F(lang_golang, version_with_multibyte_varint_length) {
  SUPRESS_UNUSED_WARNING();

  uint8_t mocked_segment[4096] = {0};
  char version_str[512] = "go1.23.0";
  memset(version_str + strlen(version_str), 'x', 150);
  version_str[158] = '\0';
  place_buildinfo_inline(mocked_segment, 100, version_str);

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    golang_find_buildinfo();
    const version_tuple_t *ver = golang_get_version();

    ASSERT_EQ(ver->semver.major, (size_t)1);
    ASSERT_EQ(ver->semver.minor, (size_t)23);
    ASSERT_EQ(ver->semver.patch, (size_t)0);
  }
}

UTEST_F(lang_golang, malformed_varint_overflow) {
  SUPRESS_UNUSED_WARNING();

  uint8_t mocked_segment[4096] = {0};
  memcpy(mocked_segment + 100, go_magic, sizeof(go_magic));
  mocked_segment[114] = 8;     // pointer size = 8 (64-bit)
  mocked_segment[115] = 0x03;  // flags: inline (0x02) | little-endian (0x01)

  // Invalid length varint: overflows size_t decoding.
  for (size_t i = 0; i < 9; i++) {
    mocked_segment[116 + i] = 0xff;
  }
  mocked_segment[125] = 0x7f;

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    bool found = golang_find_buildinfo();
    ASSERT_TRUE(found);

    const version_tuple_t *ver = golang_get_version();
    ASSERT_EQ(ver->semver.major, (size_t)0);
    ASSERT_EQ(ver->semver.minor, (size_t)0);
    ASSERT_EQ(ver->semver.patch, (size_t)0);
    EXPECT_STREQ("", ver->string);
  }
}

UTEST_F(lang_golang, truncated_buildinfo_header) {
  SUPRESS_UNUSED_WARNING();

  // Place magic near the end of buffer so there's not enough room for the full header.
  // Magic is 14 bytes, full header is 16 bytes. At offset 18 in a 32-byte buffer:
  //   18 + 14 = 32 (magic fits exactly)
  //   18 + 16 = 34 (header truncated: avail=14 < 16)
  uint8_t mocked_segment[32] = {0};
  memcpy(mocked_segment + 18, go_magic, sizeof(go_magic));

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    bool found = golang_find_buildinfo();
    // buildinfo magic is found but version extraction fails due to truncated header
    ASSERT_TRUE(found);

    const version_tuple_t *ver = golang_get_version();
    // No version extracted from truncated header
    ASSERT_EQ(ver->semver.major, (size_t)0);
    ASSERT_EQ(ver->semver.minor, (size_t)0);
    ASSERT_EQ(ver->semver.patch, (size_t)0);
  }
}

UTEST_F(lang_golang, magic_only_no_header) {
  SUPRESS_UNUSED_WARNING();

  // Just the magic bytes, nothing else (14 bytes)
  uint8_t mocked_segment[14] = {0};
  memcpy(mocked_segment, go_magic, sizeof(go_magic));

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    bool found = golang_find_buildinfo();
    ASSERT_TRUE(found);

    const version_tuple_t *ver = golang_get_version();
    // Header too short for version extraction
    ASSERT_EQ(ver->semver.major, (size_t)0);
    ASSERT_EQ(ver->semver.minor, (size_t)0);
    ASSERT_EQ(ver->semver.patch, (size_t)0);
  }
}

UTEST_F(lang_golang, partial_magic_no_match) {
  SUPRESS_UNUSED_WARNING();

  // Place only partial magic bytes (should not match)
  uint8_t mocked_segment[4096] = {0};
  memcpy(mocked_segment + 100, go_magic, sizeof(go_magic) - 2);  // missing last 2 bytes

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    bool found = golang_find_buildinfo();
    ASSERT_FALSE(found);
  }
}

UTEST_F(lang_golang, version_without_go_prefix) {
  SUPRESS_UNUSED_WARNING();

  // Hypothetical version string without "go" prefix
  uint8_t mocked_segment[4096] = {0};
  place_buildinfo_inline(mocked_segment, 100, "1.21.0");

  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    golang_find_buildinfo();
    const version_tuple_t *ver = golang_get_version();

    // No "go" prefix to strip, version used as-is
    ASSERT_EQ(ver->semver.major, (size_t)1);
    ASSERT_EQ(ver->semver.minor, (size_t)21);
    ASSERT_EQ(ver->semver.patch, (size_t)0);
    EXPECT_STREQ("1.21.0", ver->string);
  }
}

UTEST_F(lang_golang, get_version_initializes_on_first_call) {
  SUPRESS_UNUSED_WARNING();

  uint8_t mocked_segment[4096] = {0};
  place_buildinfo_inline(mocked_segment, 100, "go1.19.0");

  // Call get_version without calling find_buildinfo first.
  // get_version should trigger find_buildinfo internally.
  MOCK_DL_ITERATE_PHDR(&mocked_segment, sizeof(mocked_segment)) {
    const version_tuple_t *ver = golang_get_version();
    ASSERT_TRUE(ver->init);
    ASSERT_EQ(ver->semver.major, (size_t)1);
    ASSERT_EQ(ver->semver.minor, (size_t)19);
    ASSERT_EQ(ver->semver.patch, (size_t)0);
  }
}
