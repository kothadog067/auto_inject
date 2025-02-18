#pragma once

#include <dd/platform.h>

// as appears in
// https://github.com/dotnet/runtime/blob/main/src/installer/managed/Microsoft.NET.HostModel/AppHost/HostWriter.cs#L216C1-L225C15
char bundleHeaderPlaceholder[] = {
    // 8 bytes represent the bundle header-offset
    // Zero for non-bundle apphosts (default).

    // we ignore this because for selfcontained this might be not zero
    // 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
    // 32 bytes represent the bundle signature: SHA-256 for ".net core bundle"
    0x8b, 0x12, 0x02, 0xb9, 0x6a, 0x61, 0x20, 0x38, 0x72, 0x7b, 0x93, 0x02, 0x14, 0xd7, 0xa0, 0x32,
    0x13, 0xf5, 0xb9, 0xe6, 0xef, 0xae, 0x33, 0x18, 0xee, 0x3b, 0x2d, 0xce, 0x24, 0xb3, 0x6a, 0xae
};

char testVarPlaceholder[] = {
    // as the header does not match on the dotnet executable itself we use the following
    // matcher
    // https://github.com/dotnet/runtime/blob/37b1764e19aceaa545d8433c490b850538b8905a/src/native/corehost/hostmisc/utils.cpp#L503
    // skipping the first byte as it's value can change
    0x33, 0x38, 0x63, 0x63, 0x38, 0x32, 0x37, 0x2d, 0x65, 0x33, 0x34, 0x66, 0x2d, 0x34, 0x34, 0x35,
    0x33, 0x2d, 0x39, 0x64, 0x66, 0x34, 0x2d, 0x31, 0x65, 0x37, 0x39, 0x36, 0x65, 0x39, 0x66, 0x31,
};

/**
 * bundleHeaderPlaceholder,[padding 8 bytes],version string
 *
 * 00 00 00 00 00 00 00 00  8B 12 02 B9 6A 61 20 38  ............ja 8
 * 72 7B 93 02 14 D7 A0 32  13 F5 B9 E6 EF AE 33 18  r{...נ 2......3.
 * EE 3B 2D CE 24 B3 6A AE  D0 39 02 00 00 00 00 00  ......j.........
 * 40 28 23 29 56 65 72 73  69 6F 6E 20 36 2E 30 2E  @(#)Version 6.0.
 * 33 35 32 34 2E 34 35 39  31 38 20 40 43 6F 6D 6D  3524.45918 @Comm
 * 69 74 3A 20 62 33 35 37  66 38 36 63 65 33 62 63  it: b357f86ce3bc
 * 65 37 63 32 33 32 65 61  32 34 32 30 37 34 62 31  e7c232ea242074b1
 * 37 62 65 62 64 63 35 30  62 35 34 33 00 00 00 00  7bebdc50b543....
 * 64 33 38 63 63 38 32 37  2D 65 33 34 66 2D 34 34  d38cc827-e34f-44
 * 35 33 2D 39 64 66 34 2D  31 65 37 39 36 65 39 66  53-9df4-1e796e9f
 * 31 64 30 37 00 00 00 00  00 00 00 00 00 00 00 00  1d07............
 * 6D 79 2D 73 65 72 76 65  72 2E 64 6C 6C 00 00 00  my-server.dll...
 *
 */

#define DOTNET_STABLE_DIR                                                                          \
  "datadog-apm-library-dotnet/"                                                                    \
  "stable/"

const char *dotnet_entry_point_old_path =
    PREFIX_OLD_PKG_PATH DOTNET_STABLE_DIR "Datadog.Trace.ClrProfiler.Native.so";
const char *dotnet_entry_point_oci_path =
    PREFIX_OCI_PKG_PATH DOTNET_STABLE_DIR "Datadog.Trace.ClrProfiler.Native.so";
