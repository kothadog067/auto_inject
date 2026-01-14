add_executable(dd-inject.validate-injection-process)

target_sources(dd-inject.validate-injection-process
  PRIVATE
    main.c
)

set_target_properties(dd-inject.validate-injection-process
  PROPERTIES
    OUTPUT_NAME "validate_injection_process_${DD_INJECT_ARCH}"
)

install(
    TARGETS dd-inject.validate-injection-process
    EXPORT dd-inject.exports
    RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR}
)

