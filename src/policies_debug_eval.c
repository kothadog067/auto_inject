
#include <dd/policies/policies.h>


plcs_evaluation_result debug_string_evaluator(
    const char *policy,
    const plcs_string_comparator cmp,
    const char *ctx,
    const char *description __attribute__((unused)),
    plcs_string_evaluators eval_id __attribute__((unused))
) {
  // do whatever you want with the data :)
  return plcs_default_string_evaluator(policy, cmp, ctx, description, eval_id);
}

plcs_evaluation_result debug_numeric_evaluator(
    const long policy,
    const plcs_numeric_comparator cmp,
    const long ctx,
    const char *description __attribute__((unused)),
    plcs_numeric_evaluators eval_id __attribute__((unused))
) {
  // do whatever you want with the data :)
  return plcs_default_numeric_evaluator(policy, cmp, ctx, description, eval_id);
}

plcs_evaluation_result debug_unumeric_evaluator(
    const unsigned long policy,
    const plcs_numeric_comparator cmp,
    const unsigned long ctx,
    const char *description __attribute__((unused)),
    plcs_numeric_evaluators eval_id __attribute__((unused))
) {
  // do whatever you want with the data :)
  return plcs_default_unumeric_evaluator(policy, cmp, ctx, description, eval_id);
}
