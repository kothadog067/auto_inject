cmake_minimum_required(VERSION 3.5)

list(APPEND CMAKE_MODULE_PATH "${CMAKE_CURRENT_LIST_DIR}/cmake")

if (WIN32)
  cmake_policy(SET CMP0091 NEW)

  set(WINDOWS_EXPORT_ALL_SYMBOLS ON)

  if (DD_POLICY_STATIC_CRT)
    set(CMAKE_MSVC_RUNTIME_LIBRARY "MultiThreaded$<$<CONFIG:Debug>:Debug>")
    set(CMAKE_C_FLAGS_RELEASE "${CMAKE_C_FLAGS_RELEASE} /MT")
    set(CMAKE_C_FLAGS_DEBUG "${CMAKE_C_FLAGS_DEBUG} /MTd")
  endif ()
endif ()

project(
  datadog-libpolicy
  VERSION 0.1.0
  LANGUAGES C CXX
)

if (WIN32)
  option(DD_POLICY_STATIC_CRT "Build libpolicy with static CRT" OFF)
endif ()

# Dependencies
find_package(flatcc REQUIRED)

# Windows shenaningan
# TODO: Set per targets?

# libpolicy objects
add_library(dd_libpolicy-objects OBJECT)
add_library(dd_libpolicy::obj ALIAS dd_libpolicy-objects)

# TODO: MSVC apparently doesn't support C23 _yet_?
target_compile_features(dd_libpolicy-objects
  PUBLIC
    c_std_17
    # c_std_23
)

target_sources(dd_libpolicy-objects
  PUBLIC
    FILE_SET public_headers
    TYPE HEADERS
    BASE_DIRS include
    FILES 
      include/action.h
      include/action_ids_reader.h
      include/actions_reader.h
      include/boolean_operation.h
      include/boolean_operation_reader.h
      include/dd_types.h
      include/error_codes.h
      include/eval_ctx.h
      include/evaluation_result.h
      include/evaluation_result_reader.h
      include/evaluator.h
      include/evaluator_default.h
      include/evaluator_ids_reader.h
      include/evaluator_types.h
      include/evaluators_reader.h
      include/flatbuffers_common_reader.h
      include/nodes_reader.h
      include/policy.h
      include/policy_reader.h
  PRIVATE
    src/eval_ctx.c
    src/evaluator.c
    src/evaluator_default.c
    src/policy.c
)

target_link_libraries(dd_libpolicy-objects
  PUBLIC
    flatcc::static
)

# Bindings
add_subdirectory(bindings/cpp)

# Examples
## WLS_TEST
add_executable(wls_test ${CMAKE_SOURCE_DIR}/src/test.c)
target_link_libraries(wls_test dd_libpolicy-objects)

## WLS_CPP_EXAMPLE
add_subdirectory(examples/wls-cpp)

