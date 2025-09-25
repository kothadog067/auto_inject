add_executable(dd-inject.unit-test)

target_sources(dd-inject.unit-test
  PRIVATE
    main.c
    test_string_util.c
)

target_include_directories(dd-inject.unit-test
  PRIVATE
    ${CMAKE_CURRENT_SOURCE_DIR}/..
    ${CMAKE_CURRENT_SOURCE_DIR}/../../test
  )

target_link_libraries(dd-inject.unit-test
  PUBLIC
    dd-inject::obj
)
