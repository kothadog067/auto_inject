#pragma once

#include <evaluators_reader.h>
#include <policy.h>

#include "action.h"
#include "ctx.h"
#include "dd_types.h"
#include "evaluator_types.h"

int evaluate_buffer(void *buffer, ctx_model *ctx);
