#pragma once

#include <eval_ctx.h>

typedef int (*action_function_ptr)(BooleanResult a, flatbuffers_string_vec_t values_vec);

int action_allow_injection(BooleanResult res, char *values[], size_t value_len);
