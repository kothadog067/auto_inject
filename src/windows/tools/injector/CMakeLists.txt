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

add_executable(dd-inject.injector)

target_sources(dd-inject.injector
  PRIVATE
    main.c
)

target_link_libraries(dd-inject.injector
  PUBLIC
    detours
)

set_target_properties(dd-inject.injector
  PROPERTIES
    OUTPUT_NAME "runWithDll"
)

install(
    TARGETS dd-inject.injector
    EXPORT dd-inject.exports
    RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR}
)
