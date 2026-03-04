#include <dd/attrs.h>

#include "workload_selection_debug_eval.h"
#include "workload_selection_macros.h"

plcs_errors update_str_param(plcs_string_evaluators eval_id, const char *param) {
  return plcs_eval_ctx_set_str_eval_param(eval_id, param);
  // TODO: add a map of all used evaluators and trigger a reevaluation if needed
}

plcs_errors update_num_param(plcs_numeric_evaluators eval_id, const long param) {
  return plcs_eval_ctx_set_num_eval_param(eval_id, param);
  // TODO: add a map of all used evaluators and trigger a reevaluation if needed
}

// add all missing setters
/**
 * @brief the following macros expand to
 *
 * int wls_set_component(const char *component) {
 *  plcs_eval_ctx_register_str_evaluator(debug_string_evaluator, PLCS_STR_EVAL_COMPONENT);
 *  return update_str_param(PLCS_STR_EVAL_COMPONENT, component);
 * }
 *
 */
ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(component, PLCS_STR_EVAL_COMPONENT)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_exe, PLCS_STR_EVAL_PROCESS_EXE)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_exe_full_path, PLCS_STR_EVAL_PROCESS_EXE_FULL_PATH)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_basedir, PLCS_STR_EVAL_PROCESS_BASEDIR_PATH)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_cwd, PLCS_STR_EVAL_PROCESS_CWD)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_runtime, PLCS_STR_EVAL_RUNTIME_LANGUAGE)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(
    language_entrypoint_file,
    PLCS_STR_EVAL_RUNTIME_ENTRY_POINT_FILE
)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(language_entrypoint_jar, PLCS_STR_EVAL_RUNTIME_ENTRY_POINT_JAR)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(
    language_entrypoint_class,
    PLCS_STR_EVAL_RUNTIME_ENTRY_POINT_CLASS
)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(
    language_entrypoint_package,
    PLCS_STR_EVAL_RUNTIME_ENTRY_POINT_PACKAGE
)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(
    language_entrypoint_module,
    PLCS_STR_EVAL_RUNTIME_ENTRY_POINT_MODULE
)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(
    language_entrypoint_source,
    PLCS_STR_EVAL_RUNTIME_ENTRY_POINT_SOURCE
)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_runtime_version, PLCS_STR_EVAL_RUNTIME_VERSION)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_libc_flavor, PLCS_STR_EVAL_LIBC_FLAVOR)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_libc_version, PLCS_STR_EVAL_LIBC_VERSION)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_argv_0, PLCS_STR_EVAL_PROCESS_ARGV_0)
ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_argv_1, PLCS_STR_EVAL_PROCESS_ARGV_1)
ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_argv_2, PLCS_STR_EVAL_PROCESS_ARGV_2)
ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_argv_3, PLCS_STR_EVAL_PROCESS_ARGV_3)
ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_argv_4, PLCS_STR_EVAL_PROCESS_ARGV_4)
ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_argv_5, PLCS_STR_EVAL_PROCESS_ARGV_5)
ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_argv_n, PLCS_STR_EVAL_PROCESS_ARGV_N)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(machine_architecture, PLCS_STR_EVAL_MACHINE_ARCHITECTURE)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(hostname, PLCS_STR_EVAL_HOST_NAME)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os, PLCS_STR_EVAL_OS)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os_distro_name, PLCS_STR_EVAL_OS_DISTRO)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os_distro_version, PLCS_STR_EVAL_OS_DISTRO_VERSION)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os_distro_codename, PLCS_STR_EVAL_OS_DISTRO_CODENAME)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os_kernel_version, PLCS_STR_EVAL_OS_KERNEL_VERSION)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os_kernel_name, PLCS_STR_EVAL_OS_KERNEL_NAME)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os_user, PLCS_STR_EVAL_OS_USER)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os_user_group, PLCS_STR_EVAL_OS_USER_GROUP)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(iis_application_pool, PLCS_STR_EVAL_IIS_APPLICATION_POOL)

// Special string evaluators; (implementation will follow in a seperate PR)

// This evaluator is used to compare all process arguments against a given value
// declared here, implemented in workload_selection_process.c !
plcs_evaluation_result process_argv_evaluator(
    const char *policy,
    const plcs_string_comparator cmp,
    const char *ctx,
    const char *description,
    plcs_string_evaluators eval_id
);

ADD_STR_EVALUATOR_PARAM_SETTER(process_argv, PLCS_STR_EVAL_PROCESS_ARGV, process_argv_evaluator)

// This evaluator is used to compare JVM -D options against a given value
// declared here, implemented in lang/jvm/cmdline.c !
plcs_evaluation_result jvm_doptions_evaluator(
    const char *policy,
    const plcs_string_comparator cmp,
    const char *ctx,
    const char *description,
    plcs_string_evaluators eval_id
);

ADD_STR_EVALUATOR_PARAM_SETTER(
    runtime_doptions,
    PLCS_STR_EVAL_RUNTIME_DOPTION,
    jvm_doptions_evaluator
)
