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
