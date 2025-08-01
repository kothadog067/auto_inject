#pragma once

#include <evaluator_default.h>

EvaluationResult debug_string_evaluator(
    const char *policy,
    const StringComparator cmp,
    const char *ctx,
    const char *description __attribute__((unused)),
    StringEvaluators eval_id __attribute__((unused))
);

EvaluationResult debug_numeric_evaluator(
    const long policy,
    const NumericComparator cmp,
    const long ctx,
    const char *description __attribute__((unused)),
    NumericEvaluators eval_id __attribute__((unused))
);

EvaluationResult debug_unumeric_evaluator(
    const unsigned long policy,
    const NumericComparator cmp,
    const unsigned long ctx,
    const char *description __attribute__((unused)),
    NumericEvaluators eval_id __attribute__((unused))
);
