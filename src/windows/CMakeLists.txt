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

if(DD_INJECT_BUILD_TOOLS)
  add_subdirectory(tools/injector)
endif()

add_library(dd-inject.obj SHARED)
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
    ${CMAKE_CURRENT_SOURCE_DIR}/../configuration.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../log_types.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../strings.c
    ${CMAKE_CURRENT_SOURCE_DIR}/../crashtracker.c
)

target_include_directories(dd-inject.obj
  PRIVATE
    ${CMAKE_CURRENT_SOURCE_DIR}/../include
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
    dd-inject::obj
)

# Set the output name based on the target architecture
if(CMAKE_SIZEOF_VOID_P EQUAL 8)
  set(DD_INJECT_ARCH "x64")
elseif(CMAKE_SIZEOF_VOID_P EQUAL 4)
  set(DD_INJECT_ARCH "x86")
else()
  message(FATAL_ERROR "Unsupported architecture")
endif()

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

# Test
if (DD_INJECT_BUILD_TEST)
  add_executable(dd-inject.unit-test)

  target_sources(dd-inject.unit-test
    PRIVATE
      $<TARGET_OBJECTS:dd-inject.obj>
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_main.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_config.c
      ${CMAKE_CURRENT_SOURCE_DIR}/../test/test_configuration.c
  )

  target_include_directories(dd-inject.unit-test
    PRIVATE
      ${CMAKE_CURRENT_SOURCE_DIR}/..
      ${CMAKE_CURRENT_SOURCE_DIR}/../test
      ${CMAKE_CURRENT_SOURCE_DIR}/../include
  )
    
  target_link_libraries(dd-inject
    PRIVATE
      dd-inject::obj
  )
endif()
