#include <action.h>
#include <error_codes.h>
#include <evaluator.h>
#include <policy.h>
#include <stdio.h>
#include <stdlib.h>

#include "hardcoded-header-reader.h"

// Demo action handler for INJECT_DENY action
policies_errors ACTION_INJECT_DENY(
    EvaluationResult res,
    char *values[],
    size_t value_len,
    const char *description,
    int action_id) {
    printf("Action: DENY\n");
    printf("Description: '%s' (id: %d)\n", description, action_id);
    printf("Result: %s\n",
           res == RESULT_FALSE ? "false" :
           res == RESULT_TRUE  ? "true"  : "dont-care");

    for (size_t ix = 0; ix < value_len; ++ix) {
        printf("Value[%lu]: '%s'\n", ix, values[ix]);
    }
    return DD_ESUCCESS;
}

// Demo action handler for INJECT_ALLOW action
policies_errors ACTION_INJECT_ALLOW(
    EvaluationResult res,
    char *values[],
    size_t value_len,
    const char *description,
    int action_id) {
    printf("Action: ALLOW\n");
    printf("Description: '%s' (id: %d)\n", description, action_id);
    printf("Result: %s\n",
           res == RESULT_FALSE ? "false" :
           res == RESULT_TRUE  ? "true"  : "dont-care");

    for (size_t ix = 0; ix < value_len; ++ix) {
        printf("Value[%lu]: '%s'\n", ix, values[ix]);
    }
    return DD_ESUCCESS;
}

// Demo evaluator for runtime language detection
EvaluationResult EVALUATOR_RUNTIME_LANGUAGE(
    const char *policy,
    const StringComparator cmp,
    const char *ctx,
    const char *description,
    StringEvaluators eval_id) {
    printf("Evaluator: Runtime Language\n");
    if (policy && ctx && description) {
        printf("Policy: '%s'\n", policy);
        printf("Context: '%s'\n", ctx);
        printf("Comparator: %d\n", cmp);
        printf("Description: '%s' (id: %d)\n", description, eval_id);
    }
    return RESULT_TRUE;
}

int main() {

    // Initialize policy evaluation context
    if (eval_ctx_init() != DD_ESUCCESS) {
        fprintf(stderr, "Failed to initialize evaluation context\n");
        return EXIT_FAILURE;
    }
    printf("Evaluation context initialized\n");

    // Register evaluators and set parameters
    REGISTER_STR_EVAL_PARAM(RUNTIME_LANGUAGE, EVALUATOR_RUNTIME_LANGUAGE, "jvm");
    eval_ctx_set_str_eval_param(PROCESS_EXE_FULL_PATH, "/some/path/to/runtime");

    // Register action handlers
    eval_ctx_register_action(ACTION_INJECT_DENY, INJECT_DENY);
    eval_ctx_register_action(ACTION_INJECT_ALLOW, INJECT_ALLOW);

    // Evaluate policy
    printf("Evaluating policies from hardcoded buffer (hardcoded_policies)...\n");
    policies_errors res = evaluate_buffer(hardcoded_policies);

    if (res != DD_ESUCCESS) {
        fprintf(stderr, "Failed to evaluate policy buffer\n");
        return EXIT_FAILURE;
    }

    printf("Policy evaluation completed successfully\n");
    return EXIT_SUCCESS;
}
