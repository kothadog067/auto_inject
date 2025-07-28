#include <action.h>
#include <error_codes.h>
#include <evaluator.h>
#include <policy.h>

#include <stdio.h>
#include <stdlib.h>
#include <fcntl.h>
#include <sys/mman.h>
#include <sys/stat.h>

typedef struct mmaped_file {
    const uint8_t *data;
    size_t size;
} mmaped_file;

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

static mmaped_file mmap_files_content(const char *filepath) {
    int fd = open(filepath, O_RDONLY);
    struct stat sb;
    fstat(fd, &sb);

    char *buffer = mmap(NULL, (size_t) sb.st_size, PROT_READ, MAP_PRIVATE, fd, 0);
    if (buffer == MAP_FAILED) {
        // log error
        perror("Error mmapping file");
        return (mmaped_file){0, 0};
    }

    mmaped_file result = {
        .data = (const uint8_t *)buffer,
        .size = (size_t) sb.st_size
    };
    return result;
}

int main(int argc, char *argv[]) {
    int exit_code = EXIT_SUCCESS;
    if (argc < 2) {
        fprintf(stderr, "Usage: %s <path_to_policy_file>\n", argv[0]);
        return EXIT_FAILURE;
    }

    // Read policy file
    mmaped_file buffer = mmap_files_content(argv[1]);
    if (!buffer.data) {
        return EXIT_FAILURE;
    }

    printf("Successfully read %zu bytes from '%s'\n", buffer.size, argv[1]);

    // Initialize policy evaluation context
    if (eval_ctx_init() != DD_ESUCCESS) {
        fprintf(stderr, "Failed to initialize evaluation context\n");
        exit_code = EXIT_FAILURE;
        goto cleanup;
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
    policies_errors res = evaluate_buffer(buffer.data);

    if (res != DD_ESUCCESS) {
        fprintf(stderr, "Failed to evaluate policy buffer\n");
        return EXIT_FAILURE;
    }

    printf("Policy evaluation completed successfully\n");
    printf("Unmapping buffer...\n");


cleanup:
    if (munmap((uint8_t *)buffer.data, buffer.size) == -1) {
        perror("Error unmapping file");
        exit_code = EXIT_FAILURE;
    } else {
        printf("Buffer unmapped successfully\n");
    }
    return exit_code;
}
