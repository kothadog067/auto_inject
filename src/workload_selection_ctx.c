#include <dd/policies/policies.h>
#include "process.h"
#include "workload_selection.h"
#include "workload_selection_macros.h"

#include "lang/jvm/cmdline.h" /* jvm_doptions_evaluator */

/**
 * TODO: Consider adding tracking to these setters, if a setter was called more than once maybe
 * output a warning
 */
// basic evaluators, using default string comparison evaluator
ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(component, STR_EVAL_COMPONENT)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_exe, STR_EVAL_PROCESS_EXE)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_exe_full_path, STR_EVAL_PROCESS_EXE_FULL_PATH)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_basedir, STR_EVAL_PROCESS_BASEDIR_PATH)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_cwd, STR_EVAL_PROCESS_CWD)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_runtime, STR_EVAL_RUNTIME_LANGUAGE)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(language_entrypoint_file, STR_EVAL_RUNTIME_ENTRY_POINT_FILE)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(language_entrypoint_jar, STR_EVAL_RUNTIME_ENTRY_POINT_JAR)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(language_entrypoint_class, STR_EVAL_RUNTIME_ENTRY_POINT_CLASS)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(
    language_entrypoint_package,
    STR_EVAL_RUNTIME_ENTRY_POINT_PACKAGE
)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(
    language_entrypoint_module,
    STR_EVAL_RUNTIME_ENTRY_POINT_MODULE
)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(
    language_entrypoint_source,
    STR_EVAL_RUNTIME_ENTRY_POINT_SOURCE
)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_runtime_version, STR_EVAL_RUNTIME_VERSION)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_libc_flavor, STR_EVAL_LIBC_FLAVOR)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(process_libc_version, STR_EVAL_LIBC_VERSION)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(machine_architecture, STR_EVAL_MACHINE_ARCHITECTURE)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(hostname, STR_EVAL_HOST_NAME)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os, STR_EVAL_OS)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os_distro_name, STR_EVAL_OS_DISTRO)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os_distro_version, STR_EVAL_OS_DISTRO_VERSION)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os_distro_codename, STR_EVAL_OS_DISTRO_CODENAME)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os_kernel_version, STR_EVAL_OS_KERNEL_VERSION)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os_kernel_name, STR_EVAL_OS_KERNEL_NAME)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os_user, STR_EVAL_OS_USER)

ADD_BASIC_STR_EVALUATOR_PARAM_SETTER(os_user_group, STR_EVAL_OS_USER_GROUP)

// Special string evaluators;

// This evaluator is used to compare all process arguments against a given value
ADD_STR_EVALUATOR_PARAM_SETTER(process_argv, STR_EVAL_PROCESS_ARGV, process_argv_evaluator)

// This evaluator is used to compare JVM -D options against a given value
ADD_STR_EVALUATOR_PARAM_SETTER(runtime_doptions, STR_EVAL_RUNTIME_DOPTION, jvm_doptions_evaluator)
