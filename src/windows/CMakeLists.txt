cmake_minimum_required(VERSION 3.24...4.0)

# MSVC does not support C23. Enforce C17 instead.
set(CMAKE_C_STANDARD 17)

# Enforce static CRT
set(CMAKE_MSVC_RUNTIME_LIBRARY "MultiThreaded$<$<CONFIG:Debug>:Debug>")

project(
  dd-inject
  VERSION 0.0.1
  LANGUAGES C CXX
  DESCRIPTION "Windows library for injecting Datadog's SDKs"
)

option(DD_INJECT_BUILD_TOOLS "Enable building tools" ${PROJECT_IS_TOP_LEVEL})
option(DD_INJECT_BUILD_TEST "Enable building tests" ${PROJECT_IS_TOP_LEVEL})
option(DD_INJECT_ENABLE_CRASH "Enable crash" ${PROJECT_IS_TOP_LEVEL})

set(BUILD_SHARED_LIBS OFF CACHE BOOL "Disable shared libraries" FORCE)
set(BUILD_STATIC_LIBS ON CACHE BOOL "Build static libraries" FORCE)

# Include dependencies after setting compiler/linker options
set(OLD_CMAKE_C_FLAGS ${CMAKE_C_FLAGS})
set(OLD_CMAKE_LOG_LEVEL ${CMAKE_MESSAGE_LOG_LEVEL})

macro(get_WIN32_WINNT version)
  if(CMAKE_SYSTEM_VERSION)
    set(ver ${CMAKE_SYSTEM_VERSION})
    string(REGEX MATCH "^([0-9]+).([0-9])" ver ${ver})
    string(REGEX MATCH "^([0-9]+)" verMajor ${ver})

    # Check for Windows 10, b/c we'll need to convert to hex 'A'.
    if("${verMajor}" MATCHES "10")
      set(verMajor "A")
      string(REGEX REPLACE "^([0-9]+)" ${verMajor} ver ${ver})
    endif()

    string(REPLACE "." "" ver ${ver})
    # Prepend each digit with a zero.
    string(REGEX REPLACE "([0-9A-Z])" "0\\1" ver ${ver})
    set(${version} "0x${ver}")
  endif()
endmacro()

get_WIN32_WINNT(win_ver)

include(CheckSymbolExists)
check_symbol_exists("memmem" "string.h" HAVE_MEMMEM)

include(cmake/DDPolicyEngine.cmake)
include(cmake/Curl.cmake)
include(cmake/Mjson.cmake)

if(DD_INJECT_BUILD_TEST)
  include(cmake/PCRE2.cmake)
endif()

set(CMAKE_MESSAGE_LOG_LEVEL ${OLD_CMAKE_LOG_LEVEL})
set(CMAKE_C_STANDARD ${OLD_CMAKE_C_STANDARD})

set(INJECT_VERSION ${INJECT_VERSION})
if(NOT INJECT_VERSION)
  set(INJECT_VERSION "unknown")
endif()

message(STATUS "INJECT_VERSION: ${INJECT_VERSION}")

# Set the architecture variable based on pointer size
if(CMAKE_SIZEOF_VOID_P EQUAL 8)
  set(DD_INJECT_ARCH "x64")
elseif(CMAKE_SIZEOF_VOID_P EQUAL 4)
  set(DD_INJECT_ARCH "x86")
else()
  message(FATAL_ERROR "Unsupported architecture")
endif()

if(DD_INJECT_BUILD_TOOLS)
  add_subdirectory(tools/injector)
  add_subdirectory(tools/validate_injection_process)
endif()

# ============================================================================
# dd-inject.obj
# ============================================================================

add_library(dd-inject.obj OBJECT)
add_library(dd-inject::obj ALIAS dd-inject.obj)

target_compile_features(dd-inject.obj
  PUBLIC
    c_std_17
)

target_compile_definitions(dd-inject.obj
  PRIVATE
    LOG_SYSLOG_IDENT="dd_inject"
    INJECT_VERSION="${INJECT_VERSION}"
  PUBLIC
    CURL_STATICLIB
)

if(DD_INJECT_ENABLE_CRASH)
  target_compile_definitions(dd-inject.obj
    PUBLIC
      DD_INJECTOR_ENABLE_CRASH
  )
endif()

target_sources(dd-inject.obj
  PRIVATE
    dd_inject.c
    dotnet.c
    install_paths.c
    java.c
    python.c
    languages.c
    platform.c
    process.c
    strings.c
    crashtracker.c
    arg_parsing.c
    telemetry.c
    envs_injector.c
    paths.c
    random.c
    pe.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../arena.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../arena_str.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../configuration.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../log_types.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../strings.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../crashtracker.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../envs_injector.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../http_client.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../languages.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../telemetry_client.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../runtime_id.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../uuid.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../workload_selection.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../workload_selection_actions.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../workload_selection_eval_ctx.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../workload_selection_debug_eval.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../workload_selection_process.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../workload_selection_paths.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../lang/jvm/cmdline.c
)

if(NOT HAVE_MEMMEM)
  target_sources(dd-inject.obj
    PRIVATE
      memmem.c
  )
endif()

target_include_directories(dd-inject.obj
  PRIVATE
    ${CMAKE_CURRENT_SOURCE_DIR}/../include
    ${CMAKE_CURRENT_SOURCE_DIR}/../lang
)

target_link_libraries(dd-inject.obj
  PRIVATE
    bcrypt
    mjson::lib
    CURL::libcurl
    dd-policy-engine::static-lib
)

if (MSVC)
  target_compile_options(dd-inject.obj
    PRIVATE
      # Enable the conformant preprocessor. Required for `__VA_FORMAT`.
      /Zc:preprocessor
      /Zc:__STDC__
      /Wall
      # Suppress padding
      /wd4820
      # Suppress relative include path
      /wd4464
      # Suppress __VA_OPT__ warning
      /wd5110
      # Suppress informative message where MSVC inserted Spectre mitigation
      /wd5045
      # Detects some buffer overruns that overwrite a function's return address,
      # exception handler address, or certain types of parameters
      /GS
      # Change security-relevant warnings into errors, and set additional secure 
      # code-generation features
      /sdl
      # Enable spectre mitigation
      /Qspectre
      # Resources: <https://learn.microsoft.com/en-gb/windows/win32/winprog/using-the-windows-headers?redirectedfrom=MSDN>
      # Enable Conditional Declarations
      /D_WIN32_WINNT=${win_ver}
      # Exclude unecessary APIs
      /DWIN32_LEAN_AND_MEAN
  )
endif()

# ============================================================================
# dd-inject
# ============================================================================

add_library(dd-inject SHARED)
add_library(dd-inject::lib ALIAS dd-inject)

target_compile_features(dd-inject
  PUBLIC
    c_std_17
)

target_link_libraries(dd-inject
  PRIVATE
    dd-inject::obj
    delayimp
)

target_link_options(dd-inject
  PRIVATE
    /DELAYLOAD:bcrypt.dll
    /DELAYLOAD:ws2_32.dll
)

set_target_properties(dd-inject
  PROPERTIES
    OUTPUT_NAME "ddinjector_${DD_INJECT_ARCH}"
)

install(
    TARGETS dd-inject
    EXPORT dd-inject.exports
    DESTINATION ${CMAKE_INSTALL_LIBDIR}
    RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR}
)

# ============================================================================
# dd-inject.unit-test
# ============================================================================

if (DD_INJECT_BUILD_TEST)
  add_executable(dd-inject.unit-test)

  target_sources(dd-inject.unit-test
    PRIVATE
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_main.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_arena.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_arena_str.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_config.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_configuration.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_java_eval.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_workload_selection.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_envs.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_strings.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_uuid.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_telemetry_client.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/utils/expect_strmatch.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/utils/http_server_windows.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/windows/test_arg_parsing.c
  )

  target_include_directories(dd-inject.unit-test
    PRIVATE
      ${CMAKE_CURRENT_SOURCE_DIR}/..
      ${CMAKE_CURRENT_SOURCE_DIR}/../test
      ${CMAKE_CURRENT_SOURCE_DIR}/../include
  )

  target_compile_definitions(dd-inject.unit-test
    PRIVATE
      USE_PCRE2
      PCRE2_CODE_UNIT_WIDTH=8
      PCRE2_STATIC
  )

  target_link_libraries(dd-inject.unit-test
    PRIVATE
      dd-inject::obj
      dd-policy-engine::static-lib
      PCRE2::static
      ws2_32
      shell32
  )
endif()
