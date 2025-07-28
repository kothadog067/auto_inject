add_executable(wls_cpp_example)

set_target_properties(wls_cpp_example
  PROPERTIES
    CXX_STANDARD 20
)

target_sources(wls_cpp_example
  PRIVATE
    ${CMAKE_CURRENT_SOURCE_DIR}/reader.cc
)

target_link_libraries(wls_cpp_example dd_libpolicy-cpp)
