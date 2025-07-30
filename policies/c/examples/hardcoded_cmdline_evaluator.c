#include <action.h>
#include <error_codes.h>
#include <evaluator_default.h>
#include <evaluator.h>
#include <policy.h>
#include <stdio.h>
#include <stdlib.h>

#define DEFAULT_ALLOW_INJECTION RESULT_TRUE

EvaluationResult allow_injection = DEFAULT_ALLOW_INJECTION; // Default to allowing injection

void set_allow_injection(EvaluationResult res) {
    printf("allow_injection: '%s' -> '%s'\n", allow_injection == RESULT_TRUE ? "true" : allow_injection == RESULT_FALSE ? "false" : "dont-care", "true");
    allow_injection = res;
}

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

    switch (res) {
        case RESULT_TRUE:
            set_allow_injection(RESULT_FALSE);
            break;
        case RESULT_FALSE:
            set_allow_injection(RESULT_TRUE);
            break;
        case RESULT_ABSTAIN:
            set_allow_injection(DEFAULT_ALLOW_INJECTION);
            break;
    }
    return DD_ESUCCESS;
}


policies_errors ACTION_INJECT_ALLOW(
    EvaluationResult res,
    char *values[],
    size_t value_len,
    const char *description,
    int action_id) {
    printf("Action: ALLOW (executing DENY with !res)\n");
    return ACTION_INJECT_DENY(res == RESULT_ABSTAIN ? RESULT_ABSTAIN : !res, values, value_len, description, action_id);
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
    
    return default_string_evaluator(
        policy, cmp, ctx, description, eval_id
    );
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


void init() {
    // Initialize policy evaluation context
    if (eval_ctx_init() != DD_ESUCCESS) {
        fprintf(stderr, "Failed to initialize evaluation context\n");
        return;
    }
    printf("Evaluation context initialized\n");

    // Register action handlers
    eval_ctx_register_action(ACTION_INJECT_DENY, INJECT_DENY);
    eval_ctx_register_action(ACTION_INJECT_ALLOW, INJECT_ALLOW);
}

policies_errors test_java_classes(const char *classname, uint8_t *buffer) {
    init();
    // Register evaluators and set parameters
    REGISTER_STR_EVAL_PARAM(RUNTIME_LANGUAGE, EVALUATOR_RUNTIME_LANGUAGE, "java");
    REGISTER_STR_EVAL_PARAM(RUNTIME_ENTRY_POINT_CLASS, EVALUATOR_RUNTIME_LANGUAGE, classname);


    // Evaluate policy
    printf("test_java_classes ('%s')\n\tEvaluating policies...\n", classname);
    return evaluate_buffer(buffer);

}

policies_errors test_python_entry(const char *entry_file, uint8_t *buffer) {
    init();
    // Register evaluators and set parameters
    REGISTER_STR_EVAL_PARAM(RUNTIME_LANGUAGE, EVALUATOR_RUNTIME_LANGUAGE, "python");
    REGISTER_STR_EVAL_PARAM(RUNTIME_ENTRY_POINT_FILE, EVALUATOR_RUNTIME_LANGUAGE, entry_file);


    // Evaluate policy
    printf("test_python_entry ('%s')\n\tEvaluating policies...\n", entry_file);
    return evaluate_buffer(buffer);

}

policies_errors test_any_bin(const char *filepath, const char *runtime, uint8_t *buffer) {
    init();
    // Register evaluators and set parameters
    REGISTER_STR_EVAL_PARAM(RUNTIME_LANGUAGE, EVALUATOR_RUNTIME_LANGUAGE, runtime);
    REGISTER_STR_EVAL_PARAM(RUNTIME_ENTRY_POINT_FILE, EVALUATOR_RUNTIME_LANGUAGE, filepath);


    // Evaluate policy
    printf("test_any_bin ('%s')\n\tEvaluating policies...\n", filepath);
    return evaluate_buffer(buffer);
}

void print_test_end() {
    printf("Allow injection: %s\n", allow_injection == RESULT_TRUE ? "true" : allow_injection == RESULT_FALSE ? "false" : "dont-care");
    printf("Test completed successfully\n");
    printf("--------------------------------------------------\n");
}

void tests_java_classes(uint8_t *buffer) {
    const char *test_files[] = {
        "org.apache.hadoop.hbase",
        "org.apache.hadoop.hbase.something.someClass",
        "org.apache.hadoop",
        NULL
    };

    for (size_t i = 0; test_files[i] != NULL; i++) {
        printf("Testing binary: %s\n", test_files[i]);
        policies_errors res = test_java_classes(test_files[i], buffer);
        printf("Result for '%s': %s\n", test_files[i],
               res == DD_ESUCCESS ? "Success" : "Failure");
               print_test_end();
    }
}


void tests_python_entry(uint8_t *buffer) {
    const char *test_files[] = {
        "/bin/ls",
        "/usr/bin/python3",
        "/usr/bin/java",
        NULL
    };

    for (size_t i = 0; test_files[i] != NULL; i++) {
        printf("Testing binary: %s\n", test_files[i]);
        policies_errors res = test_python_entry(test_files[i], buffer);
        printf("Result for '%s': %s\n", test_files[i],
               res == DD_ESUCCESS ? "Success" : "Failure");
        print_test_end();
    }
}

void tests_any_bin(uint8_t *buffer) {
    struct {
        const char *path;
        const char *runtime;
    } test_cases[] = {
        {"/bin/ls", "binary"},
        {"/usr/bin/python3", "python"},
        {"/usr/bin/java", "java"},
        {NULL, NULL}
    };

    for (int i = 0; test_cases[i].path != NULL; i++) {
        printf("Testing binary: %s (runtime: %s)\n", test_cases[i].path, test_cases[i].runtime);
        policies_errors res = test_any_bin(test_cases[i].path, test_cases[i].runtime, buffer);
        printf("Result for '%s'/'%s': %s\n", test_cases[i].path, test_cases[i].runtime,
               res == DD_ESUCCESS ? "Success" : "Failure");
        print_test_end();
    }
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

    printf("Starting policy evaluation...\n");

    tests_any_bin(buffer);
    tests_java_classes(buffer);
    tests_python_entry(buffer);

    free(buffer);

    printf("Policy evaluation completed successfully\n");
    return EXIT_SUCCESS;
}
