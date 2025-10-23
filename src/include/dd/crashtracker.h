#pragma once

#define DD_STAGE(stage) crashtracker_set_stage(DD_STAGE_##stage)

#define DD_STAGE_LIST(X)                                                                           \
  /* Don't change the order of these stages */                                                     \
  X(DD_STAGE_UNINITIALIZED, "uninitialized")                                                       \
  X(DD_STAGE_START, "start")                                                                       \
                                                                                                   \
  /* Order of these stages does not matter */                                                      \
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
  X(DD_STAGE_INJECTION_ENABLED, "injection_enabled")                                               \
  X(DD_STAGE_INJECTION_SAFE, "injection_safe")                                                     \
  X(DD_STAGE_DOTNET_MATCH, "dotnet_match")                                                         \
  X(DD_STAGE_DOTNET_GET_VERSION_STRING, "dotnet_get_version_string")                               \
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
                                                                                                   \
  /* Don't change the order of these stages */                                                     \
  X(DD_STAGE_CRASH_TRACKER_UNINSTALL, "crashtracker_uninstall")                                    \
  X(DD_STAGE_END, "end")

#define DEFINE_ENUM(name, str) name,
typedef enum { DD_STAGE_LIST(DEFINE_ENUM) DD_STAGE_COUNT } dd_stage;

void crashtracker_init();
void crashtracker_uninstall();
void crashtracker_set_stage(dd_stage stage);
dd_stage crashtracker_get_stage();
const char *crashtracker_get_stage_name();

#ifdef __linux__
void crashtracker_prepare_reexec();
#endif
