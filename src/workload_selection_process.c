#include <dd/process.h>
#include <dd/workload_selection.h>

#include <dd/policies/policies.h>

plcs_evaluation_result process_argv_evaluator(
    const char *policy,
    const plcs_string_comparator cmp,
    const char *ctx __attribute__((unused)),
    const char *description __attribute__((unused)),
    plcs_string_evaluators eval_id __attribute__((unused))
) {
  args_t *process_args = process_get_args();
  if (!process_args) {
    return PLCS_EVAL_RESULT_ABSTAIN;
  }

  for (int i = 0; i < process_args->argc; i++) {
    plcs_evaluation_result res =
        plcs_default_string_evaluator(policy, cmp, process_args->argv[i], description, eval_id);
    if (res == PLCS_EVAL_RESULT_TRUE) {
      return res;
    }
  }

  return PLCS_EVAL_RESULT_FALSE;  // if we reach here, no match was found
}
