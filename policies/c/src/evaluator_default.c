#include <evaluator_default.h>


/**
 * @brief A string comparison evaluator that checks if the evaluated string
 * matches the provided parameter exactly
 * @param eval The [policy] value
 * @param param The [ctx] parameter to compare against
 * @return RESULT_X if data is corrupt or non existent, RESULT_TRUE if the strings match, RESULT_FALSE otherwise
 */
BooleanResult string_evaluator_exact(const char *eval, const char *param) {
    if (!eval || !param) {
        return RESULT_X; // 'dont-care' state
    }
    
    size_t eval_len = strlen(eval);
    size_t param_len = strlen(param);

    if (eval_len != param_len) {
        return RESULT_FALSE; // lengths differ, cannot be equal
    }

    if (strncmp(eval, param, eval_len) == 0) {
        return RESULT_TRUE;
    }
    
    return RESULT_FALSE;
}

/**
 * @brief A string comparison evaluator that checks if the evaluated string
 * matches the provided parameter as a prefix
 * @param eval The [policy] value
 * @param param The [ctx] parameter to compare against
 * @return RESULT_X if data is corrupt or non existent, RESULT_TRUE if the strings match, RESULT_FALSE otherwise
 */
BooleanResult string_evaluator_prefix(const char *eval, const char *param) {
    if (!eval || !param) {
        return RESULT_X; // 'dont-care' state
    }

    size_t eval_len = strlen(eval);
    size_t param_len = strlen(param);

    if (eval_len > param_len) {
        return RESULT_FALSE; // eval is longer than param, cannot be prefix
    }

    if (strncmp(eval, param, eval_len) == 0) {
        return RESULT_TRUE;
    }

    return RESULT_FALSE;
}

/**
 * @brief A string comparison evaluator that checks if the evaluated string
 * matches the provided parameter as a suffix
 * @param eval The [policy] value
 * @param param The [ctx] parameter to compare against
 * @return RESULT_X if data is corrupt or non existent, RESULT_TRUE if the strings match, RESULT_FALSE otherwise
 */
BooleanResult string_evaluator_suffix(const char *eval, const char *param) {
    if (!eval || !param) {
        return RESULT_X; // 'dont-care' state
    }

    size_t eval_len = strlen(eval);
    size_t param_len = strlen(param);

    if (eval_len > param_len) {
        return RESULT_FALSE; // eval is longer than param, cannot be suffix
    }

    for (size_t i = 0U; i < eval_len; ++i) {
        if (param[param_len - eval_len + i] != eval[i]) {
            return RESULT_FALSE;
        }
    }

    return RESULT_TRUE;
}


BooleanResult string_evaluator_contains(const char *eval, const char *param) {

    if (!eval || !param) {
        return RESULT_X; // 'dont-care' state
    }

    size_t eval_len = strlen(eval);
    size_t param_len = strlen(param);

    if (eval_len > param_len) {
        return RESULT_FALSE; // eval is longer than param, cannot be contained in param
    }

    if (eval_len == 0) {
        return RESULT_TRUE; // empty string is contained in any string
    }

    return (strstr(param, eval) != NULL) ? RESULT_TRUE : RESULT_FALSE;
}

BooleanResult default_string_evaluator(ns(StrEvaluator_table_t) eval, const char *param) {
  if (!eval) {
    // log error?
    return RESULT_X;
  }

  if (!param) {
    // log error?
    return RESULT_X;
  }

  switch(ns(StrEvaluator_cmp(eval))) {
    case CMP_EXACT:
      return string_evaluator_exact(ns(StrEvaluator_value(eval)), param);
    break;

    case CMP_PREFIX:
      return string_evaluator_prefix(ns(StrEvaluator_value(eval)), param);
    break;

    case CMP_SUFFIX:
      return string_evaluator_suffix(ns(StrEvaluator_value(eval)), param);
    break;

    case CMP_CONTAINS:
      return string_evaluator_contains(ns(StrEvaluator_value(eval)), param);
    break;
  }

  
  return RESULT_X;
}


BooleanResult default_numeric_evaluator(ns(NumEvaluator_table_t) eval, const long param) {
  if (!eval) {
    // log error?
    return RESULT_X;
  }

  const long value = ns(NumEvaluator_value)(eval);

  switch (ns(NumEvaluator_cmp(eval))) {
    case CMP_EQ:
      return (value == param) ? RESULT_TRUE : RESULT_FALSE;
      break;

    case CMP_GT:
      return (value > param) ? RESULT_TRUE : RESULT_FALSE;
      break;

    case CMP_GTE:
      return (value >= param) ? RESULT_TRUE : RESULT_FALSE;
      break;

      case CMP_LT:
      return (value < param) ? RESULT_TRUE : RESULT_FALSE;
      break;

      case CMP_LTE:
      return (value <= param) ? RESULT_TRUE : RESULT_FALSE;
      break;

      default:
      return RESULT_X; // log error?
      break;
  } 
}

BooleanResult default_unumeric_evaluator(ns(UNumEvaluator_table_t) eval, const unsigned long param) {
  if (!eval) {
    // log error?
    return RESULT_X;
  }

  const unsigned long value = ns(UNumEvaluator_value)(eval);

  switch (ns(UNumEvaluator_cmp(eval))) {
    case CMP_EQ:
      return (value == param) ? RESULT_TRUE : RESULT_FALSE;
      break;

    case CMP_GT:
      return (value > param) ? RESULT_TRUE : RESULT_FALSE;
      break;

    case CMP_GTE:
      return (value >= param) ? RESULT_TRUE : RESULT_FALSE;
      break;

      case CMP_LT:
      return (value < param) ? RESULT_TRUE : RESULT_FALSE;
      break;

      case CMP_LTE:
      return (value <= param) ? RESULT_TRUE : RESULT_FALSE;
      break;

      default:
      return RESULT_X; // log error?
      break;
  } 

}
