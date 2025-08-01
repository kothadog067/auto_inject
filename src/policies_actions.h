#pragma once

#include <eval_ctx.h>

typedef int (*action_function_ptr)(EvaluationResult a, flatbuffers_string_vec_t values_vec);

int action_allow_injection(EvaluationResult res, char *values[], size_t value_len);
