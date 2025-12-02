# Configure and fetch PCRE2 for regex support in tests
# PCRE2 is only needed for unit tests on Windows

include(FetchContent)

# Set policy to avoid CMake version issues with PCRE2
if(POLICY CMP0169)
  cmake_policy(SET CMP0169 NEW)
endif()

FetchContent_Declare(
  pcre2
  URL https://github.com/PCRE2Project/pcre2/releases/download/pcre2-10.47/pcre2-10.47.tar.gz
  URL_HASH SHA256=c08ae2388ef333e8403e670ad70c0a11f1eed021fd88308d7e02f596fcd9dc16
  OVERRIDE_FIND_PACKAGE
)

# Configure PCRE2 build options
set(PCRE2_BUILD_PCRE2_8 ON CACHE BOOL "Build 8-bit PCRE2 library" FORCE)
set(PCRE2_BUILD_PCRE2_16 OFF CACHE BOOL "Disable 16-bit library" FORCE)
set(PCRE2_BUILD_PCRE2_32 OFF CACHE BOOL "Disable 32-bit library" FORCE)
set(PCRE2_BUILD_TESTS OFF CACHE BOOL "Disable PCRE2 tests" FORCE)
set(PCRE2_BUILD_PCRE2GREP OFF CACHE BOOL "Disable pcre2grep" FORCE)
set(BUILD_SHARED_LIBS OFF CACHE BOOL "Disable shared libraries" FORCE)
set(BUILD_STATIC_LIBS ON CACHE BOOL "Build static libraries" FORCE)
set(PCRE2_STATIC_PIC ON CACHE BOOL "Enable position independent code" FORCE)

# Disable features we don't need
set(PCRE2_SUPPORT_JIT OFF CACHE BOOL "Disable JIT support" FORCE)
set(PCRE2_SUPPORT_UNICODE OFF CACHE BOOL "Disable Unicode support" FORCE)

# Fetch and make available
FetchContent_MakeAvailable(pcre2)

# Create alias for easier linking
if(NOT TARGET PCRE2::pcre2-8-static)
  add_library(PCRE2::pcre2-8-static ALIAS pcre2-8-static)
endif()
