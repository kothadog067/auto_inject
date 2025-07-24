
#include <evaluator_default.h>

#include "evaluation_result.h"
#include "evaluator_types.h"

EvaluationResult debug_string_evaluator(
    const char *policy,
    const StringComparator cmp,
    const char *ctx,
    const char *description __attribute__((unused)),
    StringEvaluators eval_id __attribute__((unused))
) {
  // do whatever you want with the data :)
  return default_string_evaluator(policy, cmp, ctx, description, eval_id);
}

EvaluationResult debug_numeric_evaluator(
    const long policy,
    const NumericComparator cmp,
    const long ctx,
    const char *description __attribute__((unused)),
    NumericEvaluators eval_id __attribute__((unused))
) {
  // do whatever you want with the data :)
  return default_numeric_evaluator(policy, cmp, ctx, description, eval_id);
}

EvaluationResult debug_unumeric_evaluator(
    const unsigned long policy,
    const NumericComparator cmp,
    const unsigned long ctx,
    const char *description __attribute__((unused)),
    NumericEvaluators eval_id __attribute__((unused))
) {
  // do whatever you want with the data :)
  return default_unumeric_evaluator(policy, cmp, ctx, description, eval_id);
}
