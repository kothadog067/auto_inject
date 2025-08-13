#pragma once

#include <dd/policies/evaluation_result.h>
#include <dd/policies/evaluator_types.h>
#include <dd/process.h>

void jvm_parse_cmdline(args_t *args);

const char *jvm_get_entrypoint_jar();

const char *jvm_get_entrypoint_class();

const char *jvm_get_entrypoint_source();

const char *jvm_get_entrypoint_module();

int jvm_populate_evaluators();

/**
 * @brief A custom evaluator for -D Optional arguments in the JVM cmdline arguments
 * @param policy the value to test against (remote)
 * @param cmp how to compare the values
 * @param ctx the local value to test agains (in this case it's ignored as it will iterate over the
 * list of -D options found)
 * @param description an evaluator description (used mostly for debugging)
 * @param eval_id the Evaluator ID.
 * @return
 */
plcs_evaluation_result jvm_doptions_evaluator(
    const char *policy,
    const plcs_string_comparator cmp,
    const char *ctx __attribute__((unused)),
    const char *description __attribute__((unused)),
    plcs_string_evaluators eval_id __attribute__((unused))
);
