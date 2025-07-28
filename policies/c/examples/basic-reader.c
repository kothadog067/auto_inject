#include <action.h>
#include <error_codes.h>
#include <evaluator.h>
#include <policy.h>
#include <stdio.h>
#include <stdlib.h>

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

static uint8_t *read_file_contents(const char *filepath, size_t *out_size) {
    FILE *file = fopen(filepath, "rb");
    if (!file) {
        perror("Error opening file");
        return NULL;
    }

    // Get file size
    if (fseek(file, 0, SEEK_END) != 0) {
        perror("Error seeking file");
        fclose(file);
        return NULL;
    }
    
    long file_size = ftell(file);
    if (file_size < 0) {
        perror("Error getting file size");
        fclose(file);
        return NULL;
    }
    
    if (fseek(file, 0, SEEK_SET) != 0) {
        perror("Error seeking to start of file");
        fclose(file);
        return NULL;
    }

    // Allocate buffer
    uint8_t *buffer = (uint8_t *)malloc((size_t)file_size);
    if (!buffer) {
        perror("Memory allocation failed");
        fclose(file);
        return NULL;
    }

    // Read file
    size_t bytes_read = fread(buffer, 1, (size_t)file_size, file);
    fclose(file);

    if (bytes_read != (size_t)file_size) {
        perror("Error reading file");
        free(buffer);
        return NULL;
    }

    *out_size = bytes_read;
    return buffer;
}

int main(int argc, char *argv[]) {
    if (argc < 2) {
        fprintf(stderr, "Usage: %s <path_to_policy_file>\n", argv[0]);
        return EXIT_FAILURE;
    }

    // Read policy file
    size_t buffer_size;
    uint8_t *buffer = read_file_contents(argv[1], &buffer_size);
    if (!buffer) {
        return EXIT_FAILURE;
    }
    printf("Successfully read %zu bytes from '%s'\n", buffer_size, argv[1]);

    // Initialize policy evaluation context
    if (eval_ctx_init() != DD_ESUCCESS) {
        fprintf(stderr, "Failed to initialize evaluation context\n");
        free(buffer);
        return EXIT_FAILURE;
    }
    printf("Evaluation context initialized\n");

    // Register evaluators and set parameters
    REGISTER_STR_EVAL_PARAM(RUNTIME_LANGUAGE, EVALUATOR_RUNTIME_LANGUAGE, "java");
    eval_ctx_set_str_eval_param(PROCESS_EXE_FULL_PATH, "/some/path/to/runtime");

    // Register action handlers
    eval_ctx_register_action(ACTION_INJECT_DENY, INJECT_DENY);
    eval_ctx_register_action(ACTION_INJECT_ALLOW, INJECT_ALLOW);

    // Evaluate policy
    printf("Evaluating policies...\n");
    policies_errors res = evaluate_buffer(buffer);
    free(buffer);

    if (res != DD_ESUCCESS) {
        fprintf(stderr, "Failed to evaluate policy buffer\n");
        return EXIT_FAILURE;
    }

    printf("Policy evaluation completed successfully\n");
    return EXIT_SUCCESS;
}
