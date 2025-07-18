#pragma once

#include "boolean_result.h"
#include "evaluator_types.h"

BooleanResult default_string_evaluator(ns(StrEvaluator_table_t) eval, const char *param);

BooleanResult default_numeric_evaluator(ns(NumEvaluator_table_t) eval, const long param);

BooleanResult default_unumeric_evaluator(ns(UNumEvaluator_table_t) eval, const unsigned long param);
