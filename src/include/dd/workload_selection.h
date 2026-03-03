#pragma once

#include <dd/policies/error_codes.h>
#include <dd/policies/policies.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

/**
  @brief Set the requirement policy for the given language.
  @param path The path to the requirements policy file.
**/
void wls_set_requirement_policy(const char *path);

/**
 * @brief For simplicity, this function reevaluates all the buffers so use it wisely,
 * future versions will try to cache results and only reevaluate on new data.
 * @param final indicating if this is the final evaluation we are doing.
 * @return true if injection is allowed, false otherwise.
 */
bool wls_allow_injection(bool final);

/**
 * @brief initializes the workload selection buffers, including read\parsing policy files,
 * hardcoded policies.
 *
 * @return true
 * @return false
 */
bool workload_selection_init(void);

/**
 * @brief frees all resources that were allocated during init.
 *
 * @return true
 * @return false
 */
bool workload_selection_teardown(void);

/**
 * @brief Set a language/process-specific injection default.
 *
 * This should be called after language detection to set the appropriate
 * default injection behavior based on the detected language and process type.
 * The default will be used as the starting point for policy evaluation.
 *
 * @param default_result
 *    PLCS_EVAL_RESULT_TRUE for allow by default
 *    PLCS_EVAL_RESULT_FALSE for deny by default
 */
void wls_action_set_injection_default(plcs_evaluation_result default_result);

#define STR_EVALUATOR_SIGNATURE(name) plcs_errors wls_set_##name(const char *name)
#define NUM_EVALUATOR_SIGNATURE(name) plcs_errors wls_set_##name(long name)
#define UNUM_EVALUATOR_SIGNATURE(name) plcs_errors wls_set_##name(unsigned long name)

// The following macros generate a signature for each evaluator
// We use macros to get the same signature in the declaration (here) and the definition
// (workload_selection_eval_ctx.c)

// these will declare functions in the form of wls_set_<arg>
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

STR_EVALUATOR_SIGNATURE(iis_application_pool);

// special evaluators (implementation will follow in a separate PR)
STR_EVALUATOR_SIGNATURE(process_argv);

// positional argv evaluators
STR_EVALUATOR_SIGNATURE(process_argv_0);
STR_EVALUATOR_SIGNATURE(process_argv_1);
STR_EVALUATOR_SIGNATURE(process_argv_2);
STR_EVALUATOR_SIGNATURE(process_argv_3);
STR_EVALUATOR_SIGNATURE(process_argv_4);
STR_EVALUATOR_SIGNATURE(process_argv_5);
STR_EVALUATOR_SIGNATURE(process_argv_n);

STR_EVALUATOR_SIGNATURE(runtime_doptions);

// These functions return the platform-specific paths for policy files
const char *wls_get_rc_orgwide_policies_path(const char *root_path);
const char *wls_get_rc_targeted_policies_path(const char *root_path);
const char *wls_get_user_policies_path(const char *root_path);
