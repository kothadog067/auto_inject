#pragma once

#include <action.h>
#include <error_codes.h>
#include <evaluator_types.h>

typedef struct {
  // Function pointer to the string evaluator function
  string_evaluator_function_ptr function_ptr;
  // The value to evaluate against, can be NULL if not set
  const char *value;
  // Error code if the evaluator is not registered or
  // fails !NEEDS TO BE RESET EVERY EVALUATION!
  policies_errors error;
} string_evaluator_entry;

typedef struct {
  // Function pointer to the numeric evaluator function
  numeric_evaluator_function_ptr function_ptr;
  // The value to evaluate against, can be NUM_NOT_SET if not set
  long value;
  // Error code if the evaluator is not registered or
  // fails !NEEDS TO BE RESET EVERY EVALUATION!
  policies_errors error;
} numeric_evaluator_entry;

typedef struct {
  // Function pointer to the unumeric evaluator function
  unumeric_evaluator_function_ptr function_ptr;
  // The value to evaluate against, can be UNUM_NOT_SET if not set
  unsigned long value;
  // Error code if the evaluator is not registered or
  // fails !NEEDS TO BE RESET EVERY EVALUATION!
  policies_errors error;
} unumeric_evaluator_entry;

typedef struct {
  // Function pointer to the action function
  action_function_ptr function_ptr;
  // Error code if the action is not registered or fails !NEEDS
  policies_errors error;
} action_entry;

/**
 * @brief The eval_ctx structure represents the evaluators and actions available
 * in the system. It includes:
 * - String evaluators for evaluating string-based policies.
 * - Numeric evaluators for evaluating numeric policies.
 * - Unsigned numeric evaluators for evaluating unsigned numeric policies.
 * - Action function pointers for executing actions based on evaluation results.
 *
 * The eval_ctx is initialized with default evaluators and actions,
 * for debugging purposes you can register custom evaluators and actions.
 * The model is designed to be flexible and extensible, allowing for easy
 * addition of new evaluators and actions.
 *
 * @note The eval_ctx is a mandatory component for policy evaluation.
 * It is used to store the current state of the system and to evaluate policies
 * based on that state. The model is updated as new parameters become available,
 * allowing for dynamic evaluation of policies.
 *
 * For Strings:
 * - Evaluators are registered with a function pointer and an index representing
 * the evaluator type.
 * - Parameters are set using the index and the value to evaluate against.
 * - Parameters containing `STR_NOT_SET` (`NULL`) values are considered as *not
 * set*.
 *
 * For Numerics:
 * - Evaluators are registered with a function pointer and an index representing
 * the evaluator type.
 * - Parameters are set using the index and the numeric value to evaluate
 * against.
 * - Parameters containing `NUM_NOT_SET` (`LONG_MAX`) are considered as *not
 * set*.
 *
 * For Unsigned Numerics:
 * - Evaluators are registered with a function pointer and an index representing
 * the evaluator type.
 * - Parameters are set using the index and the unsigned numeric value to
 * evaluate against.
 * - Parameters containing `UNUM_NOT_SET` (`ULONG_MAX`) are considered as *not
 * set*.
 *
 */
typedef struct eval_ctx {
  // EVALUATORS
  // (a simple map evaluator id (enum):func_ptr)
  string_evaluator_entry string_evaluators[STR_EVAL_COUNT];

  // (a simple map evaluator id (enum):func_ptr)
  numeric_evaluator_entry numeric_evaluators[NUM_EVAL_COUNT];

  // (a simple map evaluator id (enum):func_ptr)
  unumeric_evaluator_entry unumeric_evaluators[NUM_EVAL_COUNT];

  // (a simple map action id (enum):func_ptr)
  action_entry actions[ACTIONS_COUNT];

  // TODO: consider implementing this as a stack to preserve history of errors
  policies_errors error;

} eval_ctx;
