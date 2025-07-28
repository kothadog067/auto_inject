#include <error_codes.h>
#include <eval_ctx.h>
#include <evaluator_default.h>

#define DD_UNUSED(x) (void)x

/**
 * @brief A string comparison evaluator that checks if the evaluated string
 * matches the provided parameter exactly
 * @param eval The [policy] value
 * @param param The [ctx] parameter to compare against
 * @return RESULT_ABSTAIN if data is corrupt or non existent, RESULT_TRUE if the
 * strings match, RESULT_FALSE otherwise
 */
EvaluationResult string_evaluator_exact(const char *eval, const char *param) {
  if (!eval || !param) {
    return RESULT_ABSTAIN;  // 'dont-care' state
  }

  size_t eval_len = strlen(eval);
  size_t param_len = strlen(param);

  if (eval_len != param_len) {
    return RESULT_FALSE;  // lengths differ, cannot be equal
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
 * @return RESULT_ABSTAIN if data is corrupt or non existent, RESULT_TRUE if the
 * strings match, RESULT_FALSE otherwise
 */
EvaluationResult string_evaluator_prefix(const char *eval, const char *param) {
  if (!eval || !param) {
    return RESULT_ABSTAIN;  // 'dont-care' state
  }

  size_t eval_len = strlen(eval);
  size_t param_len = strlen(param);

  if (eval_len > param_len) {
    return RESULT_FALSE;  // eval is longer than param, cannot be prefix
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
 * @return RESULT_ABSTAIN if data is corrupt or non existent, RESULT_TRUE if the
 * strings match, RESULT_FALSE otherwise
 */
EvaluationResult string_evaluator_suffix(const char *eval, const char *param) {
  if (!eval || !param) {
    return RESULT_ABSTAIN;  // 'dont-care' state
  }

  size_t eval_len = strlen(eval);
  size_t param_len = strlen(param);

  if (eval_len > param_len) {
    return RESULT_FALSE;  // eval is longer than param, cannot be suffix
  }

  for (size_t i = 0U; i < eval_len; ++i) {
    if (param[param_len - eval_len + i] != eval[i]) {
      return RESULT_FALSE;
    }
  }

  return RESULT_TRUE;
}

EvaluationResult string_evaluator_contains(const char *eval, const char *param) {
  if (!eval || !param) {
    return RESULT_ABSTAIN;  // 'dont-care' state
  }

  size_t eval_len = strlen(eval);
  size_t param_len = strlen(param);

  if (eval_len > param_len) {
    return RESULT_FALSE;  // eval is longer than param, cannot be contained in
                          // param
  }

  if (eval_len == 0) {
    return RESULT_TRUE;  // empty string is contained in any string
  }

  return (strstr(param, eval) != NULL) ? RESULT_TRUE : RESULT_FALSE;
}

EvaluationResult default_string_evaluator(
    const char *policy,
    const StringComparator cmp,
    const char *ctx,
    const char *description,
    StringEvaluators eval_id
) {
  DD_UNUSED(description);
  DD_UNUSED(eval_id);

  if (!policy) {
    // log error?
    return RESULT_ABSTAIN;
  }

  if (!ctx) {
    // log error?
    return RESULT_ABSTAIN;
  }

  switch (cmp) {
    case CMP_EXACT:
      return string_evaluator_exact(policy, ctx);
      break;

    case CMP_PREFIX:
      return string_evaluator_prefix(policy, ctx);
      break;

    case CMP_SUFFIX:
      return string_evaluator_suffix(policy, ctx);
      break;

    case CMP_CONTAINS:
      return string_evaluator_contains(policy, ctx);
      break;
  }

  eval_ctx_set_str_eval_error(eval_id, DD_EUNKNOWN_CMP);
  return RESULT_ABSTAIN;
}

EvaluationResult default_numeric_evaluator(
    const long policy,
    const NumericComparator cmp,
    const long ctx,
    const char *description,
    NumericEvaluators eval_id
) {
  DD_UNUSED(description);
  DD_UNUSED(eval_id);
  switch (cmp) {
    case CMP_EQ:
      return (policy == ctx) ? RESULT_TRUE : RESULT_FALSE;
      break;

    case CMP_GT:
      return (policy > ctx) ? RESULT_TRUE : RESULT_FALSE;
      break;

    case CMP_GTE:
      return (policy >= ctx) ? RESULT_TRUE : RESULT_FALSE;
      break;

    case CMP_LT:
      return (policy < ctx) ? RESULT_TRUE : RESULT_FALSE;
      break;

    case CMP_LTE:
      return (policy <= ctx) ? RESULT_TRUE : RESULT_FALSE;
      break;

    default:
      return RESULT_ABSTAIN;  // log error?
      break;
  }
}

EvaluationResult default_unumeric_evaluator(
    const unsigned long policy,
    const NumericComparator cmp,
    const unsigned long ctx,
    const char *description,
    NumericEvaluators eval_id
) {
  DD_UNUSED(description);
  DD_UNUSED(eval_id);

  switch (cmp) {
    case CMP_EQ:
      return (policy == ctx) ? RESULT_TRUE : RESULT_FALSE;
      break;

    case CMP_GT:
      return (policy > ctx) ? RESULT_TRUE : RESULT_FALSE;
      break;

    case CMP_GTE:
      return (policy >= ctx) ? RESULT_TRUE : RESULT_FALSE;
      break;

    case CMP_LT:
      return (policy < ctx) ? RESULT_TRUE : RESULT_FALSE;
      break;

    case CMP_LTE:
      return (policy <= ctx) ? RESULT_TRUE : RESULT_FALSE;
      break;

    default:
      return RESULT_ABSTAIN;  // log error?
      break;
  }
}

#undef DD_UNUSED
