cmake_minimum_required(VERSION 3.10)

# MSVC does not support C23. Enforce C17 instead.
set(CMAKE_C_STANDARD 17)

# Enforce CRT
set(CMAKE_MSVC_RUNTIME_LIBRARY "MultiThreaded$<$<CONFIG:Debug>:Debug>")
set(CMAKE_C_FLAGS_RELEASE "${CMAKE_C_FLAGS_RELEASE} /MT")
set(CMAKE_C_FLAGS_DEBUG "${CMAKE_C_FLAGS_DEBUG} /MTd")

project(
  dd-inject
  VERSION 0.0.1
  LANGUAGES C
  DESCRIPTION "Windows library for injecting Datadog's SDKs"
)

add_library(dd-inject SHARED)
add_library(dd-inject::lib ALIAS dd-inject)

target_compile_definitions(dd-inject
  PRIVATE
    LOG_SYSLOG_IDENT="dd_inject"
)

target_compile_features(dd-inject
  PUBLIC
    c_std_17
)

target_sources(dd-inject
  PRIVATE
    dd_inject.c
    dotnet.c
    java.c
    languages.c
    platform_windows.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../src/configuration.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../src/log_types.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../src/log.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../src/strings.c
)

target_include_directories(dd-inject
  PRIVATE
    ${CMAKE_CURRENT_SOURCE_DIR}
    ${CMAKE_CURRENT_SOURCE_DIR}/../src
    ${CMAKE_CURRENT_SOURCE_DIR}/../src/include
)

if (MSVC)
  target_compile_options(dd-inject
    PRIVATE
      # Enable the conformant preprocessor. Required for `__VA_FORMAT`.
      /Zc:preprocessor
  )
endif()

install(
    TARGETS dd-inject
    EXPORT dd-inject.exports
    DESTINATION ${CMAKE_INSTALL_LIBDIR}
    RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR}
)
