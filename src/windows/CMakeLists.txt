cmake_minimum_required(VERSION 3.15)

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

include(FetchContent)

FetchContent_Declare(
  detours
  GIT_REPOSITORY https://github.com/microsoft/Detours.git
  GIT_TAG e4bfd6b03e50de46b47abfbd1e46b384f0c5f833 #v4.0.1
)

if(NOT detours_POPULATED)
  FetchContent_Populate(detours)
endif()

if(TARGET detours)
  message(FATAL_ERROR "detours target already exists.")
endif()

add_library(detours OBJECT)
target_sources(detours
  PRIVATE
    ${detours_SOURCE_DIR}/src/detours.cpp
    ${detours_SOURCE_DIR}/src/disasm.cpp
    ${detours_SOURCE_DIR}/src/modules.cpp
    ${detours_SOURCE_DIR}/src/creatwth.cpp
)

target_include_directories(detours
  PUBLIC
    ${detours_SOURCE_DIR}/src 
)

# No need to build curl executable
# SET(BUILD_CURL_EXE OFF CACHE BOOL "" FORCE)
# set(BUILD_LIBCURL_DOCS OFF CACHE BOOL "" FORCE)
# set(BUILD_MISC_DOCS OFF CACHE BOOL "" FORCE)
# set(CURL_DISABLE_TESTS ON CACHE BOOL "" FORCE)
#
# # Disable all protocols except HTTP
# SET(HTTP_ONLY ON CACHE BOOL "" FORCE)
#
# # Disable curl features
# SET(USE_ZLIB OFF CACHE BOOL "" FORCE)
# SET(USE_LIBIDN2 OFF CACHE BOOL "" FORCE)
# SET(CURL_ENABLE_SSL OFF CACHE BOOL "" FORCE)
# SET(CURL_BROTLI OFF CACHE BOOL "" FORCE)
# SET(CURL_ZSTD OFF CACHE BOOL "" FORCE)
# SET(CURL_ZLIB OFF CACHE BOOL "" FORCE)
# SET(CURL_USE_LIBSSH2 OFF CACHE BOOL "" FORCE)
# SET(CURL_USE_LIBPSL OFF CACHE BOOL "" FORCE)
# SET(CURL_DISABLE_HSTS ON CACHE BOOL "" FORCE)
# set(CURL_CA_PATH "none")
# set(CURL_CA_PATH_SET FALSE CACHE BOOL "" FORCE)
# set(CURL_DISABLE_INSTALL ON CACHE BOOL "" FORCE)
# set(CURL_DISABLE_ALTSVC ON CACHE BOOL "" FORCE)
# set(CURL_DISABLE_SRP ON CACHE BOOL "" FORCE)
#
# set(SHARE_LIB_OBJECT ON CACHE BOOL "" FORCE)
#
# FetchContent_Declare(
#   CURL
#   URL "https://github.com/curl/curl/releases/download/curl-8_8_0/curl-8.8.0.tar.gz"
#   URL_MD5 "2300048f61e6196678281a8612a873ef"
#   FIND_PACKAGE_ARGS NAMES CURL
#   EXCLUDE_FROM_ALL
#   SYSTEM
# )
#
# FetchContent_MakeAvailable(CURL)

if(DD_INJECT_BUILD_TOOLS)
  add_subdirectory(tools/injector)
endif()

add_library(dd-inject.obj OBJECT)
add_library(dd-inject::obj ALIAS dd-inject.obj)

target_compile_features(dd-inject.obj
  PUBLIC
    c_std_17
)

target_compile_definitions(dd-inject.obj
  PRIVATE
    LOG_SYSLOG_IDENT="dd_inject"
)

target_sources(dd-inject.obj
  PRIVATE
    dd_inject.c
    dotnet.c
    java.c
    languages.c
    platform.c
    strings.c
    crashtracker.c
    # delayloader.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../configuration.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../log_types.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../strings.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../crashtracker.c
    # ${CMAKE_CURRENT_SOURCE_DIR}/../http_client.c
)

target_include_directories(dd-inject.obj
  PRIVATE
   # "${curl_SOURCE_DIR}/include"
    ${CMAKE_CURRENT_SOURCE_DIR}/../include
)

target_link_libraries(dd-inject.obj
  PRIVATE
    detours
    # libcurl_shared
)

if (MSVC)
  target_compile_options(dd-inject.obj
    PRIVATE
      # Enable the conformant preprocessor. Required for `__VA_FORMAT`.
      /Zc:preprocessor
  )
endif()

add_library(dd-inject SHARED)
add_library(dd-inject::lib ALIAS dd-inject)

target_compile_features(dd-inject
  PUBLIC
    c_std_17
)

target_sources(dd-inject
  PRIVATE
    $<TARGET_OBJECTS:dd-inject.obj>
)

target_link_libraries(dd-inject
  PRIVATE
    detours
    dd-inject::obj
    # libcurl_shared
    ws2_32.lib
    delayimp.lib
)

target_link_options(dd-inject
  PUBLIC
    # /DELAYLOAD:libcurl-d.dll
    /DELAYLOAD:ws2_32.dll
)

set_target_properties(dd-inject
  PROPERTIES
    OUTPUT_NAME "ddinjector_x64"
)

install(
    TARGETS dd-inject
    EXPORT dd-inject.exports
    DESTINATION ${CMAKE_INSTALL_LIBDIR}
    RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR}
)

# Test
# if (DD_INJECT_BUILD_TEST)
#   add_executable(dd-inject.unit-test)
#
#   target_sources(dd-inject.unit-test
#     PRIVATE
#       # $<TARGET_OBJECTS:dd-inject.obj>
#       # $<TARGET_OBJECTS:detours>
#       ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_main.c
#       ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_config.c
#       ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_configuration.c
#   )
#
#   target_include_directories(dd-inject.unit-test
#     PRIVATE
#       ${CMAKE_CURRENT_SOURCE_DIR}/..
#       ${CMAKE_CURRENT_SOURCE_DIR}/../test
#       ${CMAKE_CURRENT_SOURCE_DIR}/../include
#   )
#
#   target_link_libraries(dd-inject.unit-test
#     PRIVATE
#       detours
#       dd-inject::obj
#     ws2_32.lib
#   )
# endif()
