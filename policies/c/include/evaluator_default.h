#pragma once

#include "boolean_result.h"
#include "evaluator_types.h"

BooleanResult default_string_evaluator(
    const char *policy,
    const StringComparator cmp,
    const char *ctx,
    const char *description,
    StringEvaluators eval_id
);

BooleanResult default_numeric_evaluator(
    const long policy,
    const NumericComparator cmp,
    const long ctx,
    const char *description,
    NumericEvaluators eval_id
);

BooleanResult default_unumeric_evaluator(
    const unsigned long policy,
    const NumericComparator cmp,
    const unsigned long ctx,
    const char *description,
    NumericEvaluators eval_id
);
