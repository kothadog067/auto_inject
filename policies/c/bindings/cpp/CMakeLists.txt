add_library(dd_libpolicy-cpp STATIC)
add_library(dd_libpolicy::cpp ALIAS dd_libpolicy-cpp)

target_compile_features(dd_libpolicy-cpp
  PUBLIC
    cxx_std_20
)

target_sources(dd_libpolicy-cpp
  PUBLIC
    FILE_SET cpp_public_headers
    TYPE HEADERS
    BASE_DIRS ${CMAKE_CURRENT_SOURCE_DIR}
    FILES
      ${CMAKE_CURRENT_SOURCE_DIR}/wls.h
  PRIVATE
    ${CMAKE_CURRENT_SOURCE_DIR}/wls.cc
)

target_link_libraries(dd_libpolicy-cpp
  PUBLIC
    dd_libpolicy::obj
)

install(
  TARGETS dd_libpolicy-objects dd_libpolicy-cpp
  EXPORT ${PROJECT_NAME}-export
  FILE_SET public_headers
  FILE_SET cpp_public_headers
  LIBRARY DESTINATION ${CMAKE_INSTALL_LIBDIR}
  ARCHIVE DESTINATION ${CMAKE_INSTALL_LIBDIR}
  RUNTIME DESTINATION ${CMAKE_INSTALL_LIBDIR}
)
