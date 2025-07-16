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

/**
 * @brief Context model for managing evaluators and actions.
 * This model holds function pointers for evaluators and actions,
 * as well as their corresponding parameters.
 * It allows for dynamic evaluation of policies based on the current components context.
 */
typedef struct ctx_model {
  // EVALUATORS
  // contains function pointers to all the string evaluators (a simple map enum:func_ptr)
  string_evaluator_function_ptr string_evaluators[STR_EVAL_COUNT];

  // contains parameters (a simple map enum:string_param)
  const char *string_params[STR_EVAL_COUNT];

  // contains function pointers to all the numeric evaluators (a simple map enum:func_ptr)
  numeric_evaluator_function_ptr numeric_evaluators[NUM_EVAL_COUNT];

  // contains parameters (a simple map enum:numeric_param)
  long numeric_params[NUM_EVAL_COUNT];

  // contains function pointers to all the unsigned numeric evaluators (a simple map enum:func_ptr)
  unumeric_evaluator_function_ptr unumeric_evaluators[NUM_EVAL_COUNT];

  // contains parameters (a simple map enum:unsigned numeric_param)
  unsigned long unumeric_params[NUM_EVAL_COUNT];

  // ACTIONS
  action_function_ptr actions[ACTIONS_COUNT];

} ctx_model;

/**
 * @brief Registers a new string evaluator.
 *
 * @param func_ptr a function pointer to the string evaluator function.
 * @param ix a number representing one of the StringEvaluators (up to STR_EVAL_COUNT)
 * @return int on success E_SUCCESS(0), on error < 0 CtxErr code
 */
int ctx_register_string_evaluator(string_evaluator_function_ptr func_ptr, StringEvaluators ix);

/**
 * @brief Registers a new numeric evaluator.
 *
 * @param func_ptr a function pointer to the numeric evaluator function.
 * @param ix a number representing one of the NumericEvaluators (up to NUM_EVAL_COUNT)
 * @return int on success E_SUCCESS(0), on error < 0 CtxErr code
 */
int ctx_register_numeric_evaluator(numeric_evaluator_function_ptr func_ptr, NumericEvaluators ix);

/**
 * @brief Registers a new unsigned numeric evaluator.
 *
 * @param func_ptr a function pointer to the unsigned numeric evaluator function.
 * @param ix a number representing one of the UnumericEvaluators (up to UNUM_EVAL_COUNT)
 * @return int on success E_SUCCESS(0), on error < 0 CtxErr code
 */
int ctx_register_unumeric_evaluator(unumeric_evaluator_function_ptr func_ptr, NumericEvaluators ix);

/**
 * @brief Registers a new action.
 *
 * @param action a function pointer to the action function.
 * @param ix a number representing one of the Actions (up to ACTIONS_COUNT)
 * @return int on success E_SUCCESS(0), on error < 0 CtxErr code
 */
int ctx_register_action(action_function_ptr action, Actions ix);

/**
 * @brief Sets the local string parameter for string evaluator ix
 *
 * @param value a string representing the local value to evaluate against *NOTE* caller responsible
 * for freeing.
 * @param ix a number representing one of the StringEvaluators (up to STR_EVAL_COUNT)
 * @return int on success E_SUCCESS(0), on error < 0 CtxErr code
 */
int ctx_set_str_eval_param(StringEvaluators ix, const char *value);

/**
 * @brief Sets the local numeric parameter for numeric evaluator ix
 *
 * @param ix a number representing one of the NumericEvaluators (up to NUM_EVAL_COUNT)
 * @param value the local numeric value to evaluate against
 * @return int on success E_SUCCESS(0), on error < 0 CtxErr code
 */
int ctx_set_num_eval_param(NumericEvaluators ix, const long value);

/**
 * @brief Sets the local unsigned numeric parameter for unsigned numeric evaluator ix
 *
 * @param ix a number representing one of the UnumericEvaluators (up to UNUM_EVAL_COUNT)
 * @param value the local unsigned numeric value to evaluate against
 * @return int on success E_SUCCESS(0), on error < 0 CtxErr code
 */
int ctx_set_unum_eval_param(NumericEvaluators ix, const unsigned long value);

/**
 * @brief Get the ctx object
 *
 * @return ctx_model*
 */
ctx_model *get_ctx(void);

#define REGISTER_STR_EVAL_PARAM(id, function_ptr, param)                                           \
  do {                                                                                             \
    ctx_register_string_evaluator(function_ptr, id);                                               \
    ctx_set_str_eval_param(id, param);                                                             \
  } while (0)
