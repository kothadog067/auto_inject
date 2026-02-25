#pragma once

#define DD_STAGE(stage) crashtracker_set_stage(DD_STAGE_##stage)

#define DD_STAGE_LIST(X)                                                                           \
  X(DD_STAGE_UNINITIALIZED, "uninitialized")                                                       \
  X(DD_STAGE_START, "start")                                                                       \
  X(DD_STAGE_END, "end")                                                                           \
  X(DD_STAGE_CONFIG_INIT, "config_init")                                                           \
  X(DD_STAGE_LOG_INIT, "log_init")                                                                 \
  X(DD_STAGE_CRASH_TRACKER_INIT, "crashtracker_init")                                              \
  X(DD_STAGE_RUNTIME_ID_INIT, "runtime_id_init")                                                   \
  X(DD_STAGE_PLATFORM_INIT, "platform_init")                                                       \
  X(DD_STAGE_PROCESS_INIT, "process_init")                                                         \
  X(DD_STAGE_LANGUAGE_INIT, "language_init")                                                       \
  X(DD_STAGE_RECORD_MEMFD_INFO, "record_memfd_info")                                               \
  X(DD_STAGE_GO_PROCESSOR_INJECT, "go_processor_inject")                                           \
  X(DD_STAGE_GO_PROCESSOR_INJECT_CHILD, "go_processor_inject_child")                               \
  X(DD_STAGE_GO_PROCESSOR_INJECT_PARENT, "go_processor_inject_parent")                             \
  X(DD_STAGE_GO_PROCESSOR_INJECT_PARENT_READ_PIPE, "go_processor_inject_parent_read_pipe")         \
  X(DD_STAGE_GO_PROCESSOR_INJECT_PARENT_WAITPID, "go_processor_inject_parent_waitpid")             \
  X(DD_STAGE_GO_PROCESSOR_INJECT_PARENT_PARSE_AND_SET_ENVS,                                        \
    "go_processor_inject_parent_parse_and_set_envs")                                               \
  X(DD_STAGE_TELEMETRY_RELEASE, "telemetry_release")                                               \
  X(DD_STAGE_CRASH_TRACKER_UNINSTALL, "crashtracker_uninstall")                                    \
  X(DD_STAGE_INJECTION_ENABLED, "injection_enabled")                                               \
  X(DD_STAGE_INJECTION_SAFE, "injection_safe")                                                     \
  X(DD_STAGE_DOTNET_MATCH, "dotnet_match")                                                         \
  X(DD_STAGE_DOTNET_GET_VERSION_STRING, "dotnet_get_version_string")                               \
  X(DD_STAGE_DOTNET_INJECT, "dotnet_inject")                                                       \
  X(DD_STAGE_JVM_MATCH, "jvm_match")                                                               \
  X(DD_STAGE_JVM_GET_VERSION_STRING, "jvm_get_version_string")                                     \
  X(DD_STAGE_JVM_INJECT, "jvm_inject")                                                             \
  X(DD_STAGE_NODEJS_MATCH, "nodejs_match")                                                         \
  X(DD_STAGE_NODEJS_GET_VERSION_STRING, "nodejs_get_version_string")                               \
  X(DD_STAGE_PHP_MATCH, "php_match")                                                               \
  X(DD_STAGE_PHP_GET_VERSION_STRING, "php_get_version_string")                                     \
  X(DD_STAGE_PHP_INJECT, "php_inject")                                                             \
  X(DD_STAGE_PYTHON_MATCH, "python_match")                                                         \
  X(DD_STAGE_PYTHON_GET_VERSION_STRING, "python_get_version_string")                               \
  X(DD_STAGE_PYTHON_INJECT, "python_inject")                                                       \
  X(DD_STAGE_RUBY_MATCH, "ruby_match")                                                             \
  X(DD_STAGE_RUBY_GET_VERSION_STRING, "ruby_get_version_string")                                   \
  X(DD_STAGE_RUBY_INJECT, "ruby_inject")                                                           \
  X(DD_STAGE_GOLANG_MATCH, "golang_match")                                                         \
  X(DD_STAGE_GOLANG_INJECT, "golang_inject")                                                       \
  X(DD_STAGE_WLS_PLATFORM, "wls_platform")                                                         \
  X(DD_STAGE_WLS_PROCESS, "wls_process")                                                           \
  X(DD_STAGE_WLS_LANGUAGE, "wls_language")                                                         \
  X(DD_STAGE_INJECTOR_PRINT_DEBUG, "injector_print_debug")                                         \
  X(DD_STAGE_PROCESS_POPULATE_MAIN_EXEC_PATH, "process_populate_main_exec_path")                   \
  X(DD_STAGE_PROCESS_UPDATE_POLICIES, "process_update_policies")                                   \
  X(DD_STAGE_PROCESS_EXTRACT_ARGV_ARGC, "process_extract_argv_argc")

#define DEFINE_ENUM(name, str) name,
typedef enum { DD_STAGE_LIST(DEFINE_ENUM) DD_STAGE_COUNT } dd_stage;

void crashtracker_init(void);
void crashtracker_uninstall(void);
void crashtracker_set_stage(dd_stage stage);
const char *crashtracker_get_stage_name(void);
