cmake_minimum_required(VERSION 3.5)

project(
  auto-inject
  VERSION 0.0.1
  LANGUAGES C
  DESCRIPTION "Windows library for injecting Datadog's SDKs"
)

# NOTE: MSVC apparently doesn't support C23 _yet_
# Enforce C17
set(CMAKE_C_STANDARD 17)

add_library(auto-inject.lib SHARED)
add_library(auto-inject::lib ALIAS auto-inject.lib)

target_compile_definitions(auto-inject.lib
  PRIVATE
    LOG_SYSLOG_IDENT="dd_inject"
    _CRT_SECURE_NO_WARNINGS=""
)

target_compile_features(auto-inject.lib
  PUBLIC
    c_std_17
)

target_sources(auto-inject.lib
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

target_include_directories(auto-inject.lib
  PRIVATE
    ${CMAKE_CURRENT_SOURCE_DIR}
    ${CMAKE_CURRENT_SOURCE_DIR}/../src
    ${CMAKE_CURRENT_SOURCE_DIR}/../src/include
)

install(
    TARGETS auto-inject.lib
    EXPORT auto-inject.exports
    DESTINATION ${CMAKE_INSTALL_LIBDIR}
    RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR}
)
