cmake_minimum_required(VERSION 3.15)

# MSVC does not support C23. Enforce C17 instead.
set(CMAKE_C_STANDARD 17)

# Enforce static CRT
set(CMAKE_MSVC_RUNTIME_LIBRARY "MultiThreaded$<$<CONFIG:Debug>:Debug>")

project(
  dd-inject
  VERSION 0.0.1
  LANGUAGES C
  DESCRIPTION "Windows library for injecting Datadog's SDKs"
)

option(DD_INJECT_BUILD_TESTS "Enable building tests" ${PROJECT_IS_TOP_LEVEL})

add_library(dd-inject.objects OBJECT)
add_library(dd-inject::obj  ALIAS dd-inject.objects)

target_compile_definitions(dd-inject.objects
  PRIVATE
    LOG_SYSLOG_IDENT="dd_inject"
)

target_compile_features(dd-inject.objects
  PUBLIC
    c_std_17
)

target_sources(dd-inject.objects
  PRIVATE
    dd_inject.c
    dotnet.c
    java.c
    languages.c
    platform.c
    strings.c
    string_util.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../configuration.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../log_types.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../strings.c
)

target_include_directories(dd-inject.objects
  PRIVATE
    ${CMAKE_CURRENT_SOURCE_DIR}/../include
)

if (MSVC)
  target_compile_options(dd-inject.objects
    PRIVATE
      # Enable the conformant preprocessor. Required for `__VA_FORMAT`.
      /Zc:preprocessor
  )
endif()

install(
    TARGETS dd-inject.objects
    EXPORT dd-inject.exports
    DESTINATION ${CMAKE_INSTALL_LIBDIR}
    RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR}
)

add_library(dd-inject.lib SHARED)
add_library(dd-inject::lib ALIAS dd-inject.lib)

target_sources(dd-inject.lib
  PRIVATE
    $<TARGET_OBJECTS:dd-inject.objects>
)

target_link_libraries(dd-inject.lib
  PUBLIC
    dd-inject.objects
)

set_target_properties(dd-inject.lib
  PROPERTIES 
    OUTPUT_NAME "dd-inject"
)

if(DD_INJECT_BUILD_TESTS)
  add_subdirectory(test)
endif()
