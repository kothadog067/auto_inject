#include <dd/log.h>

#include <dd/policies/evaluator_default.h>
#include <dd/workload_selection.h>

plcs_evaluation_result debug_string_evaluator(
    const char *policy,
    const plcs_string_comparator cmp,
    const char *ctx,
    const char *description __attribute__((unused)),
    plcs_string_evaluators eval_id __attribute__((unused))
) {
  plcs_evaluation_result res =
      plcs_default_string_evaluator(policy, cmp, ctx, description, eval_id);
  // [description:evaluator name] [remote value][compare type][local value] = [result]
  DD_LOG_DEBUG(
      "[%s:%s] [%s][%s][%s] = [%s]", description, plcs_string_evaluators_to_string(eval_id), policy,
      plcs_string_comparator_to_string(cmp), ctx, plcs_evaluation_result_to_string(res)
  );
  return res;
}

plcs_evaluation_result debug_numeric_evaluator(
    const long policy,
    const plcs_numeric_comparator cmp,
    const long ctx,
    const char *description __attribute__((unused)),
    plcs_numeric_evaluators eval_id __attribute__((unused))
) {
  plcs_evaluation_result res =
      plcs_default_numeric_evaluator(policy, cmp, ctx, description, eval_id);
  // [description:evaluator name] [remote value][compare type][local value] = [result]
  DD_LOG_DEBUG(
      "[%s:%s] [%ld][%s][%ld] = [%s]", description, plcs_numeric_evaluators_to_string(eval_id),
      policy, plcs_numeric_comparator_to_string(cmp), ctx, plcs_evaluation_result_to_string(res)
  );
  return res;
}

plcs_evaluation_result debug_unumeric_evaluator(
    const unsigned long policy,
    const plcs_numeric_comparator cmp,
    const unsigned long ctx,
    const char *description __attribute__((unused)),
    plcs_numeric_evaluators eval_id __attribute__((unused))
) {
  plcs_evaluation_result res =
      plcs_default_unumeric_evaluator(policy, cmp, ctx, description, eval_id);
  // [description:evaluator name] [remote value][compare type][local value] = [result]
  DD_LOG_DEBUG(
      "[%s:%s] [%lu][%s][%lu] = [%s]", description, plcs_numeric_evaluators_to_string(eval_id),
      policy, plcs_numeric_comparator_to_string(cmp), ctx, plcs_evaluation_result_to_string(res)
  );
  return res;
}
