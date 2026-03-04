#include <dd/attrs.h>
#include <dd/log.h>
#include <dd/policies/policies.h>
#include <dd/process.h>
#include <dd/workload_selection.h>

plcs_evaluation_result process_argv_evaluator(
    const char *policy,
    const plcs_string_comparator cmp,
    const char *ctx,
    const char *description,
    plcs_string_evaluators eval_id
) {
  UNUSED(ctx);
  UNUSED(description);
  UNUSED(eval_id);
  const args_t *process_args = process_get_args();
  if (!process_args) {
    return PLCS_EVAL_RESULT_ABSTAIN;
  }

  for (int i = 0; i < process_args->argc; i++) {
    plcs_evaluation_result res =
        plcs_default_string_evaluator(policy, cmp, process_args->argv[i], description, eval_id);
    if (res == PLCS_EVAL_RESULT_TRUE) {
      DD_LOG_DEBUG(
          "Debug String Evaluator: [%s](%s [%s] %s = %s)[%s]\n",
          plcs_string_evaluators_to_string(eval_id), policy, plcs_string_comparator_to_string(cmp),
          process_args->argv[i], plcs_evaluation_result_to_string(res), description
      );
      return res;
    }
  }

  DD_LOG_DEBUG(
      "Debug String Evaluator: [%s](no argv match found for '%s')",
      plcs_string_evaluators_to_string(eval_id), policy
  );
  return PLCS_EVAL_RESULT_FALSE;
}
