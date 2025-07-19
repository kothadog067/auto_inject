#pragma once

/**
 *
 * The context model represents the local system or component and includes:
 * 1. Function pointers for supported evaluators (string, numeric, unsigned numeric).
 * 2. Parameters associated with each evaluator type (string, numeric, unsigned numeric).
 * 3. Function pointers for supported actions.
 *
 * Since evaluation may occur at various stages of the application lifecycle,
 * the model should be updated promptly as new parameters become available.
 *
 */

#include "action.h"
#include "evaluator_types.h"

#include <limits.h>

#define STR_NOT_SET NULL
#define NUM_NOT_SET LONG_MAX
#define UNUM_NOT_SET ULONG_MAX


/**
 * @brief The eval_ctx structure represents the evaluators and actions available in the system.
 * It includes:
 * - String evaluators for evaluating string-based policies.
 * - Numeric evaluators for evaluating numeric policies.
 * - Unsigned numeric evaluators for evaluating unsigned numeric policies.
 * - Action function pointers for executing actions based on evaluation results.
 * 
 * The eval_ctx is initialized with default evaluators and actions,
 * for debugging purposes you can register custom evaluators and actions.
 * The model is designed to be flexible and extensible, allowing for easy addition of new evaluators and actions.
 * 
 * @note The eval_ctx is a mandatory component for policy evaluation.
 * It is used to store the current state of the system and to evaluate policies based on that state.
 * The model is updated as new parameters become available, allowing for dynamic evaluation of policies.
 * 
 * For Strings:
 * - Evaluators are registered with a function pointer and an index representing the evaluator type.
 * - Parameters are set using the index and the value to evaluate against.
 * - Parameters containing `STR_NOT_SET` (`NULL`) values are considered as *not set*.
 * 
 * For Numerics:
 * - Evaluators are registered with a function pointer and an index representing the evaluator type.
 * - Parameters are set using the index and the numeric value to evaluate against.
 * - Parameters containing `NUM_NOT_SET` (`LONG_MAX`) are considered as *not set*.
 * 
 * For Unsigned Numerics:
 * - Evaluators are registered with a function pointer and an index representing the evaluator type.
 * - Parameters are set using the index and the unsigned numeric value to evaluate against.
 * - Parameters containing `UNUM_NOT_SET` (`ULONG_MAX`) are considered as *not set*.
 * 
 */
typedef struct eval_ctx {
  // EVALUATORS
  // contains function pointers to all the string evaluators (a simple map enum:func_ptr)
  string_evaluator_function_ptr string_evaluators[STR_EVAL_COUNT];

  // contains the computed value for each potential string evaluator which user's policies  
  // will be evaluated against. (a simple map StringEvaluators:string_param)
  const char *string_params[STR_EVAL_COUNT];

  // contains function pointers to all the numeric evaluators (a simple map enum:func_ptr)
  numeric_evaluator_function_ptr numeric_evaluators[NUM_EVAL_COUNT];

  // contains the computed value for each potential numeric evaluator which user's policies  
  // will be evaluated against. (a simple map NumericEvaluators:numeric_param)
  long numeric_params[NUM_EVAL_COUNT];

  // contains function pointers to all the unsigned numeric evaluators (a simple map enum:func_ptr)
  unumeric_evaluator_function_ptr unumeric_evaluators[NUM_EVAL_COUNT];

  // contains the computed value for each potential numeric evaluator which user's policies  
  // will be evaluated against. (a simple map NumericEvaluators:unumeric_param)
  unsigned long unumeric_params[NUM_EVAL_COUNT];

  // ACTIONS
  action_function_ptr actions[ACTIONS_COUNT];

} eval_ctx;

 /**
  * @brief Registers a new string evaluator.
  *
  * @param func_ptr a function pointer to the string evaluator function.
  * @param ix a number representing one of the StringEvaluators (up to STR_EVAL_COUNT)
  * @return int on success E_SUCCESS(0), on error > 0 policies_errors code
  */
int ctx_register_string_evaluator(string_evaluator_function_ptr func_ptr, StringEvaluators ix);

/**
 * @brief Registers a new numeric evaluator.
 *
 * @param func_ptr a function pointer to the numeric evaluator function.
 * @param ix a number representing one of the NumericEvaluators (up to NUM_EVAL_COUNT)
 * @return int on success E_SUCCESS(0), on error > 0 policies_errors code
 */
int ctx_register_numeric_evaluator(numeric_evaluator_function_ptr func_ptr, NumericEvaluators ix);

/**
 * @brief Registers a new unsigned numeric evaluator.
 *
 * @param func_ptr a function pointer to the unsigned numeric evaluator function.
 * @param ix a number representing one of the UnumericEvaluators (up to UNUM_EVAL_COUNT)
 * @return int on success E_SUCCESS(0), on error > 0 policies_errors code
 */
int ctx_register_unumeric_evaluator(unumeric_evaluator_function_ptr func_ptr, NumericEvaluators ix);

/**
 * @brief Registers a new action.
 *
 * @param action a function pointer to the action function.
 * @param ix a number representing one of the Actions (up to ACTIONS_COUNT)
 * @return int on success E_SUCCESS(0), on error > 0 policies_errors code
 */
int ctx_register_action(action_function_ptr action, Actions ix);

/**
 * @brief Sets the local string parameter for string evaluator ix
 *
 * @param value a string representing the local value to evaluate against *NOTE* caller responsible
 * for freeing.
 * @param ix a number representing one of the StringEvaluators (up to STR_EVAL_COUNT)
 * @return int on success E_SUCCESS(0), on error > 0 policies_errors code
 */
int ctx_set_str_eval_param(StringEvaluators ix, const char *value);

/**
 * @brief Sets the local numeric parameter for numeric evaluator ix
 *
 * @param ix a number representing one of the NumericEvaluators (up to NUM_EVAL_COUNT)
 * @param value the local numeric value to evaluate against
 * @return int on success E_SUCCESS(0), on error > 0 policies_errors code
 */
int ctx_set_num_eval_param(NumericEvaluators ix, const long value);

/**
 * @brief Sets the local unsigned numeric parameter for unsigned numeric evaluator ix
 *
 * @param ix a number representing one of the UnumericEvaluators (up to UNUM_EVAL_COUNT)
 * @param value the local unsigned numeric value to evaluate against
 * @return int on success E_SUCCESS(0), on error > 0 policies_errors code
 */
int ctx_set_unum_eval_param(NumericEvaluators ix, const unsigned long value);

/**
 * @brief Get the ctx object
 * 
 * @return eval_ctx* 
 */
eval_ctx *get_eval_ctx(void);

/**
 * @brief Initializes the context model.
 * This function sets all evaluator function pointers to NULL and parameters to their 'not set' values
 * @return 
 */
int eval_ctx_init(void);

#define REGISTER_STR_EVAL_PARAM(id, function_ptr, param)                                           \
  do {                                                                                             \
    ctx_register_string_evaluator(function_ptr, id);                                               \
    ctx_set_str_eval_param(id, param);                                                             \
  } while (0)
