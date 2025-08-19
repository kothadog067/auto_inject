#pragma once

#include <dd/policies/evaluation_result.h>
#include <dd/policies/evaluator_types.h>
#include <stdbool.h>

#define STR_EVALUATOR_SIGNATURE(name) int wls_set_##name(const char *name)
#define NUM_EVALUATOR_SIGNATURE(name) int wls_set_##name(long name)
#define UNUM_EVALUATOR_SIGNATURE(name) int wls_set_##name(unsigned long name)

int update_str_param(plcs_string_evaluators eval_id, const char *param);
int update_num_param(plcs_numeric_evaluators eval_id, const long param);

plcs_evaluation_result allow_injection(void);

plcs_evaluation_result debug_string_evaluator(
    const char *policy,
    const plcs_string_comparator cmp,
    const char *ctx,
    const char *description __attribute__((unused)),
    plcs_string_evaluators eval_id __attribute__((unused))
);

plcs_evaluation_result debug_numeric_evaluator(
    const long policy,
    const plcs_numeric_comparator cmp,
    const long ctx,
    const char *description __attribute__((unused)),
    plcs_numeric_evaluators eval_id __attribute__((unused))
);

plcs_evaluation_result debug_unumeric_evaluator(
    const unsigned long policy,
    const plcs_numeric_comparator cmp,
    const unsigned long ctx,
    const char *description __attribute__((unused)),
    plcs_numeric_evaluators eval_id __attribute__((unused))
);

/**
 * @brief Used to initialize the workload selection module
 */
bool wls_init();

/**
 * @brief This function can be used to query if we can inject or not
 * @return true if we can continue with injection, false if we should bail
 */
bool wls_inject();

STR_EVALUATOR_SIGNATURE(component);

STR_EVALUATOR_SIGNATURE(process_exe);

STR_EVALUATOR_SIGNATURE(process_exe_full_path);

STR_EVALUATOR_SIGNATURE(process_basedir);

STR_EVALUATOR_SIGNATURE(process_cwd);

STR_EVALUATOR_SIGNATURE(process_runtime);

STR_EVALUATOR_SIGNATURE(language_entrypoint_file);

STR_EVALUATOR_SIGNATURE(language_entrypoint_jar);

STR_EVALUATOR_SIGNATURE(language_entrypoint_class);

STR_EVALUATOR_SIGNATURE(language_entrypoint_package);

STR_EVALUATOR_SIGNATURE(language_entrypoint_module);

STR_EVALUATOR_SIGNATURE(language_entrypoint_source);

STR_EVALUATOR_SIGNATURE(process_runtime_version);

STR_EVALUATOR_SIGNATURE(process_libc_flavor);

STR_EVALUATOR_SIGNATURE(process_libc_version);

STR_EVALUATOR_SIGNATURE(machine_architecture);

STR_EVALUATOR_SIGNATURE(hostname);

STR_EVALUATOR_SIGNATURE(os);

STR_EVALUATOR_SIGNATURE(os_distro_name);

STR_EVALUATOR_SIGNATURE(os_distro_codename);

STR_EVALUATOR_SIGNATURE(os_distro_version);

STR_EVALUATOR_SIGNATURE(os_user);

STR_EVALUATOR_SIGNATURE(os_user_group);

STR_EVALUATOR_SIGNATURE(os_kernel_version);

STR_EVALUATOR_SIGNATURE(os_kernel_name);

// special evaluators
STR_EVALUATOR_SIGNATURE(process_argv);

STR_EVALUATOR_SIGNATURE(runtime_doptions);
